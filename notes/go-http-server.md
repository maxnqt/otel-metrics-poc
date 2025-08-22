# Idiomatic, Production-Ready HTTP Servers in Go

- From small projects to large
    - Structuring servers and handlers for maximum maintainability 
    - Tips and tricks for optimizing for a quick startup and graceful shutdown 
    - How to handle common work that applies to many types of requests
    - Going deep on properly testing your services
- I used to prefer `http.HandlerFunc` over `http.Handler` but enough third-party libraries think about `http.Handler` first that it makes sense to embrace that
- `http.HandlerFunc` is still extremely useful, but now most things are represented as the interface type (it doesn’t make much difference either way)
- The server is the backbone of any Go service
- The `NewServer` function makes the main `http.Handler`
    - Usually, have one per service and rely on HTTP routes to divert traffic to the right handlers within each service because
    - `NewServer` is a big constructor that takes in all dependencies as arguments
    - It returns an `http.Handler` if possible, which can be a dedicated type for more complex situations
    - It usually configures its own muxer and calls out to `routes.go`
- The `NewServer` constructor is responsible for all the top-level HTTP stuff that applies to all endpoints, like CORS, auth middleware, and logging
- 

## Credits

- [https://grafana.com/blog/2024/02/09/how-i-write-http-services-in-go-after-13-years/](https://grafana.com/blog/2024/02/09/how-i-write-http-services-in-go-after-13-years/)
- []()
