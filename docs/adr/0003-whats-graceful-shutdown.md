 A graceful shutdown ensures that your service can terminate safely while completing existing operations, rather than abruptly stopping and potentially leaving tasks unfinished.

"mux:=http.NewServeMux()"
 The HTTP server receives requests, while the mux decides where those requests should go.

 "server.ListenAndServe()"
 this starts the server.

 "signal.Notify(stop, os.Interrupt, syscall.SIGTERM)"
 This tells Go to deliver specific operating system signals to the stop channel.

 "ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)"
 context- carries cancellation signals, deadlines, and certain request-scoped values across function calls.
 cancel- A function that explicitly cancels the context and releases associated resources.
 
 "<-stop"
 This blocks until a signal is received.

 "server.Shutdown(ctx)"
 This tells the server to stop accepting new connections, wait for ongoing requests to finish (within the 15-second timeout), and then shut down.

 