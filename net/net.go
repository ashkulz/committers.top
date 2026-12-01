package net

import "net/http"
import "fmt"
import "io/ioutil"
import "log"
import "strconv"
import "time"

type Requester func(req *http.Request) ([]byte, error)

type Wrapper func(Requester) Requester

func Compose(wrappers ...Wrapper) Wrapper {
	return func(r Requester) Requester {
		for _, wrapper := range wrappers {
			r = wrapper(r)
		}
		return r
	}
}

func TokenAuth(token string) Wrapper {
	return func(r Requester) Requester {
		return func(req *http.Request) ([]byte, error) {
			req.Header.Add("Authorization", fmt.Sprintf("bearer %s", token))
			return r(req)
		}
	}
}

var (
	resumeAt time.Time    // when GitHub's rate limit allows the next request
	sleep    = time.Sleep // replaced in tests
)

func MakeRequester(client *http.Client) Requester {
	return func(req *http.Request) ([]byte, error) {
		if wait := time.Until(resumeAt); wait > 0 {
			log.Printf("Rate limit reached, waiting %v", wait.Round(time.Second))
			sleep(wait)
		}
		resp, err := client.Do(req)

		if err != nil {
			return []byte{}, err
		}
		defer resp.Body.Close()

		// wait for Retry-After seconds, for the reset once no points are left, or else a minute after a 403/429:
		// https://docs.github.com/en/rest/using-the-rest-api/best-practices-for-using-the-rest-api#handle-rate-limit-errors-appropriately
		if seconds, err := strconv.Atoi(resp.Header.Get("Retry-After")); err == nil {
			resumeAt = time.Now().Add(time.Duration(seconds) * time.Second)
		} else if resp.Header.Get("X-RateLimit-Remaining") == "0" {
			// GraphQL refuses with a 200 until the reset:
			// https://docs.github.com/en/graphql/overview/rate-limits-and-query-limits-for-the-graphql-api#exceeding-the-rate-limit
			reset, _ := strconv.Atoi(resp.Header.Get("X-RateLimit-Reset"))
			resumeAt = time.Unix(int64(reset), 0)
		} else if resp.StatusCode == http.StatusForbidden || resp.StatusCode == http.StatusTooManyRequests {
			// a secondary rate limit without Retry-After:
			// https://docs.github.com/en/graphql/overview/rate-limits-and-query-limits-for-the-graphql-api#secondary-rate-limits
			resumeAt = time.Now().Add(time.Minute)
		}
		if resp.StatusCode >= 500 { // a timeout is a 502 with an HTML page, so don't hand that on as the body
			return []byte{}, fmt.Errorf("%s from %s", resp.Status, req.URL)
		}

		bodyText, err := ioutil.ReadAll(resp.Body)
		if err != nil {
			return []byte{}, err
		}

		return bodyText, nil
	}
}
