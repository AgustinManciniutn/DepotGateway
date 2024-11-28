// Pipeline builder to chain middleware filters for a API Gateway. This also aspires to acommodate observability later on.
package pipelines

import (
	"net/http"
	//"strings"
)

type Builder struct {
	//public
	MiddlewareHandlers [](func(next http.HandlerFunc) http.HandlerFunc)

	//private
	middlewareSet bool
	initialized   bool
	built         bool
}

// Makes a new default builder.
func GetBuilder() *Builder {
	return &Builder{
		middlewareSet: false,
		initialized:   true,
		built:         false,
	}
}

// Adds a handler to the pipeline builder's MiddlewareHandlers, the handler should return a bool that determines weather to move next or not.
// Add each handler in the same order the pipeline is intended to be built.
func (builder *Builder) AddPipelineSection(nextFunction func(next http.HandlerFunc) http.HandlerFunc) {
	if !builder.initialized {
		panic("Initialize the builder before adding handlers.")
	}
	builder.MiddlewareHandlers = append(builder.MiddlewareHandlers, nextFunction)
}

// BuildPipeline builds the pipeline by chaining the middleware handlers.
// Each middleware wraps the next handler in the chain.
//
// Returns: a http.HandlerFunc that executes the handlers in order.
func (builder *Builder) BuildPipeline() http.HandlerFunc {
	// Start with the final handler that does nothing or handles the request's end
	finalHandler := func(w http.ResponseWriter, r *http.Request) {
		// Final handler logic (if any)
	}

	// Chain middleware in reverse order
	for i := len(builder.MiddlewareHandlers) - 1; i >= 0; i-- {
		middleware := builder.MiddlewareHandlers[i]
		finalHandler = middleware(finalHandler)
	}

	return finalHandler
}
