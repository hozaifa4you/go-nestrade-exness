# go-nestrade-exness

A Go client foundation for integrating with Exness APIs.

```go
client, err := exness.NewClient("https://api.example.com", nil)
if err != nil {
    log.Fatal(err)
}

var account struct {
    ID string `json:"id"`
}
if err := client.Do(ctx, http.MethodGet, "account", nil, &account); err != nil {
    log.Fatal(err)
}
```

`Client.Do` sends and receives JSON over HTTP. Supply the API base URL and
relative endpoint required by your Exness API account. Authentication and
endpoint-specific trading methods are not included yet.
