package routertest

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strconv"
	"strings"
)

// Client sends in-memory requests to one handler and returns responses with
// chainable assertions. It holds the explicit TestingT for every report and no
// context, server or cookie jar: each request is independent and uses
// context.Background. Requests are built with http.NewRequestWithContext as a
// client would, not parsed as a server would: Host comes from an absolute
// target and is empty for a path-only one, and RequestURI is empty. Use an
// absolute target such as "http://example.test/path" when a handler reads
// r.Host. A Client is safe to reuse sequentially; concurrent use is
// limited by the handler's own synchronization and the TestingT value.
type Client struct {
	testingT TestingT
	handler  http.Handler
}

// NewClient returns a client for handler that reports failures through
// testingT. A nil handler is reported when a request is sent.
func NewClient(testingT TestingT, handler http.Handler) *Client {
	testingT.Helper()
	return &Client{testingT: testingT, handler: handler}
}

// Get sends a bodyless GET request to target.
func (client *Client) Get(target string) *Response {
	client.testingT.Helper()
	return client.Request(http.MethodGet, target).Send()
}

// Delete sends a bodyless DELETE request to target.
func (client *Client) Delete(target string) *Response {
	client.testingT.Helper()
	return client.Request(http.MethodDelete, target).Send()
}

// PostJSON sends value encoded as a JSON POST body to target.
func (client *Client) PostJSON(target string, value any) *Response {
	client.testingT.Helper()
	return client.Request(http.MethodPost, target).WithJSON(value).Send()
}

// Request starts a request description that Send executes. Nothing is sent
// until Send, so headers, cookies and a body can be added in any order.
func (client *Client) Request(method, target string) *Request {
	return &Request{client: client, method: method, target: target, header: make(http.Header)}
}

// Request describes one pending in-memory request. Its methods mutate and
// return the same value; it is not safe for concurrent use.
type Request struct {
	client  *Client
	method  string
	target  string
	header  http.Header
	cookies []*http.Cookie
	body    []byte
	err     error
}

// WithHeader adds a request header value, keeping earlier values for name.
func (request *Request) WithHeader(name, value string) *Request {
	request.header.Add(name, value)
	return request
}

// WithCookie adds a request cookie. The cookie is copied when Send runs.
func (request *Request) WithCookie(cookie *http.Cookie) *Request {
	request.cookies = append(request.cookies, cookie)
	return request
}

// WithBody sets the request body and its Content-Type. The bytes are copied.
func (request *Request) WithBody(contentType string, body []byte) *Request {
	request.body = bytes.Clone(body)
	request.header.Set("Content-Type", contentType)
	return request
}

// WithJSON sets value, encoded with encoding/json, as an application/json
// body. An encoding failure is reported by Send.
func (request *Request) WithJSON(value any) *Request {
	encoded, err := json.Marshal(value)
	if err != nil {
		request.err = fmt.Errorf("encode JSON body: %w", err)
		return request
	}
	return request.WithBody("application/json", encoded)
}

// Send executes the request synchronously against the client's handler. An
// invalid method or target, a nil cookie, a body encoding error or a nil
// handler fails the test; if Fatalf returns, the result is a Response without
// a recording, and its assertions report that instead of panicking.
func (request *Request) Send() *Response {
	testingT := request.client.testingT
	testingT.Helper()
	response := &Response{testingT: testingT}
	if request.err != nil {
		testingT.Fatalf("send %s %s: %v", request.method, request.target, request.err)
		return response
	}
	if isNilHTTPHandler(request.client.handler) {
		testingT.Fatalf("send %s %s: nil handler", request.method, request.target)
		return response
	}
	httpRequest, err := http.NewRequestWithContext(
		context.Background(), request.method, request.target, bytes.NewReader(request.body),
	)
	if err != nil {
		testingT.Fatalf("create request: %v", err)
		return response
	}
	httpRequest.Header = request.header.Clone()
	for _, cookie := range request.cookies {
		if cookie == nil {
			testingT.Fatalf("send %s %s: nil cookie", request.method, request.target)
			return response
		}
		httpRequest.AddCookie(cookie)
	}
	response.Recorder = httptest.NewRecorder()
	request.client.handler.ServeHTTP(response.Recorder, httpRequest)
	return response
}

func isNilHTTPHandler(handler http.Handler) bool {
	if handler == nil {
		return true
	}
	value := reflect.ValueOf(handler)
	switch value.Kind() { //nolint:exhaustive // Only nilable kinds can hold a typed nil handler.
	case reflect.Pointer, reflect.Func, reflect.Map, reflect.Slice, reflect.Chan, reflect.Interface:
		return value.IsNil()
	default:
		return false
	}
}

// Response is one recorded response with chainable assertions. Every
// assertion reports through the client's TestingT and returns the same
// Response, so a chain continues when a test double's Fatalf returns.
type Response struct {
	testingT TestingT
	// Recorder is the raw recording; nil when the request could not be sent.
	Recorder *httptest.ResponseRecorder
}

func (response *Response) recorded() bool {
	response.testingT.Helper()
	if response.Recorder == nil {
		response.testingT.Fatalf("no recorded response: the request was not sent")
		return false
	}
	return true
}

// AssertStatus requires the recorded status code.
func (response *Response) AssertStatus(expected int) *Response {
	response.testingT.Helper()
	if response.recorded() && response.Recorder.Code != expected {
		response.testingT.Fatalf("response status: got %d, want %d", response.Recorder.Code, expected)
	}
	return response
}

// AssertHeader requires the first value of the response header name to equal
// expected. A missing header fails. Headers are read from the recorded
// response, so a header set after the first Write is absent, as on the wire.
func (response *Response) AssertHeader(name, expected string) *Response {
	response.testingT.Helper()
	if !response.recorded() {
		return response
	}
	values := response.Recorder.Result().Header.Values(name)
	if len(values) == 0 {
		response.testingT.Fatalf("response header %q: missing, want %q", name, expected)
	} else if values[0] != expected {
		response.testingT.Fatalf("response header %q: got %q, want %q", name, values[0], expected)
	}
	return response
}

// AssertHeaderMissing requires that the response has no header name.
func (response *Response) AssertHeaderMissing(name string) *Response {
	response.testingT.Helper()
	if response.recorded() {
		if values := response.Recorder.Result().Header.Values(name); len(values) > 0 {
			response.testingT.Fatalf("response header %q: got %q, want it missing", name, values)
		}
	}
	return response
}

// AssertCookie requires a Set-Cookie for name with value. When the response
// sets name more than once, the last one is compared, as a browser keeps it.
func (response *Response) AssertCookie(name, value string) *Response {
	response.testingT.Helper()
	if !response.recorded() {
		return response
	}
	cookie := response.cookie(name)
	if cookie == nil {
		response.testingT.Fatalf("response cookie %q: missing, want %q", name, value)
	} else if cookie.Value != value {
		response.testingT.Fatalf("response cookie %q: got %q, want %q", name, cookie.Value, value)
	}
	return response
}

// AssertCookieMissing requires that the response sets no cookie name.
func (response *Response) AssertCookieMissing(name string) *Response {
	response.testingT.Helper()
	if response.recorded() {
		if cookie := response.cookie(name); cookie != nil {
			response.testingT.Fatalf("response cookie %q: got %q, want it missing", name, cookie.Value)
		}
	}
	return response
}

func (response *Response) cookie(name string) *http.Cookie {
	var found *http.Cookie
	for _, cookie := range response.Recorder.Result().Cookies() {
		if cookie.Name == name {
			found = cookie
		}
	}
	return found
}

// AssertBodyContains requires the response body to contain fragment.
func (response *Response) AssertBodyContains(fragment string) *Response {
	response.testingT.Helper()
	if response.recorded() && !strings.Contains(response.Recorder.Body.String(), fragment) {
		response.testingT.Fatalf("response body %q: want it to contain %q", response.Recorder.Body.String(), fragment)
	}
	return response
}

// AssertJSON requires the JSON body value at path to equal expected. A path
// is dot-separated object keys and array indexes, such as "data.items.0.id";
// the empty path selects the whole document, and keys containing dots cannot
// be addressed. expected is encoded with encoding/json and compared as JSON
// values, with numbers compared exactly, so 7 matches 7.0 but not "7".
func (response *Response) AssertJSON(path string, expected any) *Response {
	response.testingT.Helper()
	if !response.recorded() {
		return response
	}
	actual, err := response.jsonAt(path)
	if err != nil {
		response.testingT.Fatalf("response JSON %q: %v", path, err)
		return response
	}
	encoded, err := json.Marshal(expected)
	if err != nil {
		response.testingT.Fatalf("response JSON %q: encode expected value: %v", path, err)
		return response
	}
	want, err := decodeJSON(encoded)
	if err != nil {
		response.testingT.Fatalf("response JSON %q: decode expected value: %v", path, err)
		return response
	}
	if !jsonEqual(actual, want) {
		got, _ := json.Marshal(actual)
		response.testingT.Fatalf("response JSON %q: got %s, want %s", path, got, encoded)
	}
	return response
}

// AssertJSONMissing requires that path selects no value in the JSON body.
// An explicit null is present, so it fails this assertion.
func (response *Response) AssertJSONMissing(path string) *Response {
	response.testingT.Helper()
	if !response.recorded() {
		return response
	}
	if _, err := response.jsonAt(path); err == nil {
		response.testingT.Fatalf("response JSON %q: present, want it missing", path)
	} else if !errors.Is(err, errNoJSONValue) {
		response.testingT.Fatalf("response JSON %q: %v", path, err)
	}
	return response
}

// errNoJSONValue separates an absent path from an undecodable body, so
// AssertJSONMissing never passes on malformed JSON.
var errNoJSONValue = errors.New("no value")

func (response *Response) jsonAt(path string) (any, error) {
	document, err := decodeJSON(response.Recorder.Body.Bytes())
	if err != nil {
		return nil, fmt.Errorf("decode body: %w", err)
	}
	if path == "" {
		return document, nil
	}
	current := document
	for segment := range strings.SplitSeq(path, ".") {
		switch node := current.(type) {
		case map[string]any:
			value, ok := node[segment]
			if !ok {
				return nil, fmt.Errorf("%w at key %q", errNoJSONValue, segment)
			}
			current = value
		case []any:
			index, err := strconv.Atoi(segment)
			if err != nil || index < 0 || index >= len(node) {
				return nil, fmt.Errorf("%w at index %q of %d elements", errNoJSONValue, segment, len(node))
			}
			current = node[index]
		default:
			return nil, fmt.Errorf("%w at %q: parent is not an object or array", errNoJSONValue, segment)
		}
	}
	return current, nil
}

func decodeJSON(data []byte) (any, error) {
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()
	var value any
	if err := decoder.Decode(&value); err != nil {
		return nil, err
	}
	if _, err := decoder.Token(); err != io.EOF {
		return nil, fmt.Errorf("trailing data after JSON value")
	}
	return value, nil
}

// maximumExactExponent keeps exact comparison cheap: big.Rat expands decimal
// exponents, so a body like 1e999999999 could otherwise allocate gigabytes.
const maximumExactExponent = 1000

func numbersEqual(left, right string) bool {
	if left == right {
		return true
	}
	if !exponentWithin(left) || !exponentWithin(right) {
		return false
	}
	leftNumber, leftOK := new(big.Rat).SetString(left)
	rightNumber, rightOK := new(big.Rat).SetString(right)
	return leftOK && rightOK && leftNumber.Cmp(rightNumber) == 0
}

func exponentWithin(number string) bool {
	index := strings.IndexAny(number, "eE")
	if index < 0 {
		return true
	}
	exponent, err := strconv.Atoi(number[index+1:])
	return err == nil && exponent >= -maximumExactExponent && exponent <= maximumExactExponent
}

func jsonEqual(left, right any) bool {
	switch leftValue := left.(type) {
	case json.Number:
		rightValue, ok := right.(json.Number)
		if !ok {
			return false
		}
		return numbersEqual(leftValue.String(), rightValue.String())
	case map[string]any:
		rightValue, ok := right.(map[string]any)
		if !ok || len(leftValue) != len(rightValue) {
			return false
		}
		for key, value := range leftValue {
			other, exists := rightValue[key]
			if !exists || !jsonEqual(value, other) {
				return false
			}
		}
		return true
	case []any:
		rightValue, ok := right.([]any)
		if !ok || len(leftValue) != len(rightValue) {
			return false
		}
		for index := range leftValue {
			if !jsonEqual(leftValue[index], rightValue[index]) {
				return false
			}
		}
		return true
	default:
		return left == right
	}
}
