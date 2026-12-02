- Go has an offline doc -> `go doc 'fn name'`
- Since methods on structs use * like `func (r *Rectangle) Area()...`, go internally replaces the `rectangle.Area()`call to`&rectangle.Area()` but when calling Area on it via a function like checkArea, we need to explicitly pass the`&rectangle`for it to be able to call`.Area()`
- `ListenAndServe` will start a web server listening on a port, creating a goroutine for every request and running it against a Handler.
- The `HandlerFunc` type is an adapter to allow the use of ordinary functions as HTTP handlers. If f is a function with the appropriate signature, HandlerFunc(f) is a Handler that calls f. Basically, we don't need to create a struct and then add a method ServeHTTP to it, HandlerFunc saves us that. If we don't use it, we'd have to create a struct and define ServeHTTP to it.
- In order to pass arguments to struct, we can simply set them while defining the struct in 2 ways
	1. For multiple args, we can pass the values in the order they're defined
	2. But the cleaner way is to be always passed as named

  ```golang
  	// Positional (order matters!):
  		&PlayerServer{&store, myLogger}

  		// Named (recommended, clear):
  		&PlayerServer{
  			store:  &store,
  			logger: myLogger,
  		}
  ```
