package main

import (
	"fmt"
	"gateway-server/Application"
	"gateway-server/ConfigurationManager"
	"gateway-server/HttpGlobal/Pipeline"
	"gateway-server/Proxy"
	"net/http"
)

func main() {
	fmt.Println("Hello World")
	var config = ConfigurationManager.GetConfiguration()
	fmt.Println(config.API.BaseURL)

	var app, err = app.InitializeApplication()

	if err != nil {
		panic("Error while initializing service pool.")
	}

	//ar https8080proxy = proxy.New("http://localhost:5066")
	//ar ws44339Proxy = proxy.New("wss://localhost:44339")
	//ar ws51347Proxy = proxy.New("ws://localhost:51347/Depot")

	var https8080proxy = proxyHandler.New(proxyHandler.URIOptions{
		Scheme:   "http",
		Domain:   "localhost",
		Port:     5066,
		BasePath: "",
	})

	var ws44339Proxy = proxyHandler.New(proxyHandler.URIOptions{
		Scheme:   "wss",
		Domain:   "localhost",
		Port:     44339,
		BasePath: "",
	})

	var ws44377Proxy = proxyHandler.New(proxyHandler.URIOptions{
		Scheme:   "wss",
		Domain:   "localhost",
		Port:     44377,
		BasePath: "",
	})

	var ws51347Proxy = proxyHandler.New(proxyHandler.URIOptions{
		Scheme:   "ws",
		Domain:   "localhost",
		Port:     51347,
		BasePath: "/Depot",
	})

	builder := pipelines.GetBuilder()

	//builder.AddHandler(https8080proxy.ProxyHandler)
	//builder.AddHandler(ws44339Proxy.ProxyHandler)
	//builder.AddHandler(ws44377Proxy.ProxyHandler)
	//builder.AddHandler(ws51347Proxy.ProxyHandler)

	//builder.AddHandler(middleware.AuthMiddleware)
	builder.AddHandler(app.AuthMiddleware.Handle)
	builder.AddHandler(https8080proxy.ProxyHandlerAndReturn)

	var pipeline = builder.BuildPipeline()

	http.ListenAndServe(":8080", http.HandlerFunc(pipeline))

	//blazor client framework related listening
	http.ListenAndServe(":44339", http.HandlerFunc(ws44339Proxy.ProxyHandler))
	http.ListenAndServe(":44377", http.HandlerFunc(ws44377Proxy.ProxyHandler))
	http.ListenAndServe(":51347", http.HandlerFunc(ws51347Proxy.ProxyHandler))
}
