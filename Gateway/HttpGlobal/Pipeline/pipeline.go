// Pipeline builder to chain middleware filters for a API Gateway. This also aspires to acommodate observability later on.
package pipelines

import (
	"net/http"
	//"strings"
)

type Builder struct {
	//public
	MiddlewareHandlers []func(http.ResponseWriter, *http.Request) bool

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
func (builder *Builder) AddPipelineSection(function func(http.ResponseWriter, *http.Request) bool) {
	if !builder.initialized {
		panic("Initialize the builder before adding handlers.")
	}
	builder.MiddlewareHandlers = append(builder.MiddlewareHandlers, function)
}

// Builds the pipeline with builder's MiddelwareHandlers, each handler should dictaminate weather to move forward down the pipeline or not.
//
// Returns: a http.HandlerFunc that executes the handlers.
func (builder *Builder) BuildPipeline() http.HandlerFunc {
	// Start with a "final handler" that does nothing or handles the request's end

	var finalHandler http.HandlerFunc = func(w http.ResponseWriter, r *http.Request) {
		// Final logic can go here
	}

	// Build the pipeline by chaining middleware functions in reverse order
	for i := len(builder.MiddlewareHandlers) - 1; i >= 0; i-- {
		middleware := builder.MiddlewareHandlers[i]
		next := finalHandler

		// Wrap each middleware function to call the next one
		finalHandler = func(w http.ResponseWriter, r *http.Request) {
			var goNext = middleware(w, r) // Call the current middleware
			if goNext {
				//recursive
				next(w, r) // Call the next in the chain
			}
		}
	}

	return finalHandler
}
