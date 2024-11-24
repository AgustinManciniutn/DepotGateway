package main

import (
	"fmt"
	"gateway-domain/Constants"
	"gateway-server/ConfigurationManager"
	"net/http"
	//"github.com/google/wire"
	"gateway-server/Proxy"
)

func main() {
	fmt.Println("Hello World")
	fmt.Println(ApiConstants.Policies.WebPolicy) // This should work if Domain is defined as shown
	var config = ConfigurationManager.GetConfiguration()
	fmt.Println(config.API.BaseURL) // This should work if Domain is defined as shown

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

	http.ListenAndServe(":8080", http.HandlerFunc(https8080proxy.ProxyHandler))
	http.ListenAndServe(":44339", http.HandlerFunc(ws44339Proxy.ProxyHandler))
	http.ListenAndServe(":44377", http.HandlerFunc(ws44377Proxy.ProxyHandler))
	http.ListenAndServe(":51347", http.HandlerFunc(ws51347Proxy.ProxyHandler))
}
