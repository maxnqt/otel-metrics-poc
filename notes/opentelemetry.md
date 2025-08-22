# A Primer on Observability (w/ OpenTelemetry)

- OpenTelemtry: open source, vendor- and tool-agnostic observability framework and toolkit
- Designed to facilitate the generation, export, and collection of telemetry data such as traces, metrics, and logs
- Enables easy instrumentation of your applications and systems, regardless of the programming language, infrastructure, and runtime environments used
    - You own the data that you generate (no vendor lock-in)
    - You only have to learn a single set of APIs and conventions
- Backend (storage) and frontend (visualization) of telemetry data are intentionally left to other tools

---

- Observability is the ability to understand the internal state of a system by examining its outputs
- In the context of software, this means being able to understand the internal state of a system by examining its telemetry data, which includes traces, metrics, and logs
- To make a system observable, it must be instrumented
    - The code must emit traces, metrics, or logs
    - The instrumented data must then be sent to an observability backend

---

Major components of OpenTelemetry

- A specification for all components
- A standard protocol that defines the shape of telemetry data
- Semantic conventions that define a standard naming scheme for common telemetry data types
- APIs that define how to generate telemetry data
- Language SDKs that implement the specification, APIs, and export of telemetry data
- A library ecosystem that implements instrumentation for common libraries and frameworks
- Automatic instrumentation components that generate telemetry data without requiring code changes
- The OpenTelemetry Collector, a proxy that receives, processes, and exports telemetry data

---

- OpenTelemetry is the mechanism by which application code is instrumented to help make a system observable
- Observability lets you understand a system from the outside by letting you ask questions about that system without knowing its inner workings
- It allows you to easily troubleshoot and handle novel problems, that is, “unknown unknowns”
- It also helps you answer the question “Why is this happening?”
- To ask those questions about your system, your application must be properly instrumented
- The application code must emit signals such as traces, metrics, and logs
- An application is properly instrumented when developers don’t need to add more instrumentation to troubleshoot an issue, because they have all of the information they need

---

- **Telemetry** refers to data emitted from a system and its behavior
- The data can come in the form of traces, metrics, and logs
- **Reliability** answers the question: “Is the service doing what users expect it to be doing (at all times)?”
- **Metrics** are aggregations over a period of time of numeric data about your infrastructure or application
- **SLI** (Service Level Indicator) represents a measurement of a service’s behavior
- A good SLI measures your service from the perspective of your users (e.g. the speed at which a web page loads)
- **SLO** (Service Level Objective) represents the means by which reliability is communicated to an organization/other teams
- This is accomplished by attaching one or more SLIs to business value

---

Distributed tracing

- Distributed tracing lets you observe requests as they propagate through complex, distributed systems
- Distributed tracing improves the visibility of your application or system’s health and lets you debug behavior that is difficult to reproduce locally
- It is essential for distributed systems, which commonly have nondeterministic problems or are too complicated to reproduce locally
- To understand distributed tracing, you need to understand the role of each of its components: logs, spans, and traces

Logs

- A **log** is a timestamped message emitted by services or other components
- Unlike traces, they aren’t necessarily associated with any particular user request or transaction
- Logs aren’t enough for tracking code execution, as they usually lack contextual information, such as where they were called from
- They become far more useful when they are included as part of a **span**, or when they are correlated with a trace and a span

Spans

- A **span** represents a unit of work or operation
- Spans track specific operations that a request makes, painting a picture of what happened during the time in which that operation was executed
- A span contains _name_, _time-related data_, _structured log messages_, and _other metadata_ (that is, **Attributes**) to provide information about the operation it tracks

Span attributes

- **Span attributes** are metadata attached to a span

Distributed traces

- A **distributed trace** (or _trace_) records the paths taken by requests (made by an application or end-user) as they propagate through multi-service architectures, like microservice and serverless applications
- A trace is made of one or more spans
- The first span represents the **root span**
- Each root span represents a request from start to finish
- The spans underneath the parent provide a more in-depth context of what occurs during a request (or what steps make up a request)
- Tracing makes debugging and understanding distributed systems easier by breaking down what happens within a request as it flows through a distributed system
- Many Observability backends visualize traces as waterfall diagrams
- Waterfall diagrams show the parent-child relationship between a root span and its child spans
- When a span encapsulates another span, this also represents a nested relationship

---

Context propagation

- Context propagation enables Distributed Tracing
- With context propagation, signals can be correlated with each other, regardless of where they are generated
- Although not limited to tracing, context propagation allows traces to build causal information about a system across services that are arbitrarily distributed across process and network boundaries
- To understand context propagation, you need to understand two separate concepts: context and propagation

Context

- **Context** is an object that contains the information for the sending and receiving service, or execution unit, to correlate one signal with another
- For example, if service A calls service B, then a span from service A whose ID is in context will be used as the parent span for the next span created in service B
- The trace ID that is in context will be used for the next span created in service B as well, which means that the span is part of the same trace as the span from service A

Propagation

- Propagation is the mechanism that moves context between services and processes
- It serializes or deserializes the context object and provides the relevant information to be propagated from one service to another
- Propagation is usually handled by instrumentation libraries and is transparent to the user
- In the event that you need to manually propagate context, you can use the Propagators API
- OpenTelemetry maintains several official propagators
- The default propagator is using the headers specified by the W3C TraceContext specification

---

- The purpose of OpenTelemetry is to collect, process, and export signals
- **Signals** are system outputs that describe the underlying activity of the operating system and applications running on a platform
- A signal can be _something you want to measure at a specific point in time_, like temperature or memory usage, _or an event that goes through the components of your distributed system that you’d like to trace_
- You can group different signals together to observe the inner workings of the same piece of technology under different angles
- OpenTelemetry currently supports:
    - Traces
    - Metrics
    - Logs
    - Baggage

---

- A **trace** is the path of a request through your application
- The **root span** denotes the beginning and end of the entire operation
- The root span has the `trace_id` field, but no `parent_id` (null)
- Spans of the same trace share the same `trace_id` as the root span, additionally they have a `parent_id` matching the preceeding span's id
- To summarize what makes a trace: spans share the same `trace_id`, and the `parent_id` field represents a hierarchy
- Spans are similar to a structured log
- Traces can be thought of as a collection of structured logs with context, correlation, hierarchy, and more baked in
- However, these “structured logs” can come from different processes, services, VMs, data centers, and so on
- This is what allows tracing to represent an end-to-end view of any system

---

- Components needed for instrumenting code using traces:
    - Tracer Provider
    - Tracer
    - Trace Exporter
    - Context Propagation
    - Spans

---

- A **Tracer Provider** (sometimes called `TracerProvider`) is a factory for `Tracer`s
- In most applications, a Tracer Provider is initialized once and its lifecycle matches the application’s lifecycle
- Tracer Provider initialization also includes Resource and Exporter initialization
- It is typically the first step in tracing with OpenTelemetry
- In some language SDKs, a global Tracer Provider is already initialized for you

---

- A **Tracer** creates spans containing more information about what is happening for a given operation, such as a request in a service
- Tracers are created from Tracer Providers

---

- **Trace Exporters** send traces to a consumer
- This consumer can be standard output for debugging and development-time, the _OpenTelemetry Collector_, or any open source or vendor backend of your choice

---

- **Context Propagation** is the core concept that enables Distributed Tracing
- With Context Propagation, Spans can be correlated with each other and assembled into a trace, regardless of where Spans are generated

---

- A *span* represents a unit of work or operation
- Spans are the building blocks of Traces
- In OpenTelemetry, they include the following information:
    - Name
    - Parent span ID (empty for root spans)
    - Start and End Timestamps
    - Span Context
    - Attributes
    - Span Events
    - Span Links
    - Span Status
- Spans can be nested, as is implied by the presence of a parent span ID: child spans represent sub-operations
- This allows spans to more accurately capture the work done in an application

Span Context

- **Span context** is an immutable object on every span that contains the following:
    - The Trace ID representing the trace that the span is a part of
    - The span’s Span ID
    - Trace Flags, a binary encoding containing information about the trace
    - Trace State, a list of key-value pairs that can carry vendor-specific trace information
- Span context is the part of a span that is serialized and propagated alongside Distributed Context and Baggage
- Because Span Context contains the Trace ID, it is used when creating Span Links

Attributes

- **Attributes** are key-value pairs that contain metadata that you can use to annotate a Span to carry information about the operation it is tracking
- You can add attributes to spans during or after span creation
- _Prefer adding attributes at span creation_ to make the attributes available to SDK sampling
- If you have to add a value after span creation, update the span with the value
- Attributes have the following rules that each language SDK implements:
    - Keys must be non-null string values
    - Values must be a non-null string, boolean, floating point value, integer, or an array of these values
- Additionally, there are Semantic Attributes, which are known naming conventions for metadata that is typically present in common operations
- _It’s helpful to use semantic attribute naming wherever possible_ so that common kinds of metadata are standardized across systems

Span Events

- A **Span Event** can be thought of as a structured log message (or annotation) on a Span, _typically used to denote a meaningful, singular point in time during the Span’s duration_
- For example, consider two scenarios in a web browser:
    - Tracking a page load
    - Denoting when a page becomes interactive
- A Span is best used to the first scenario because it’s an operation with a start and an end
- A Span Event is best used to track the second scenario because it represents a meaningful, singular point in time
- Since span events also contain attributes, the question of when to use events instead of attributes might not always have an obvious answer
- To inform your decision, consider whether a specific timestamp is meaningful
- For example, when you’re tracking an operation with a span and the operation completes, you might want to add data from the operation to your telemetry
    - If the timestamp in which the operation completes is meaningful or relevant, attach the data to a span event
    - If the timestamp isn’t meaningful, attach the data as span attributes

Span Links

- **Links** exist so that you can associate one span with one or more spans, implying a causal relationship
- For example, let’s say we have a distributed system where some operations are tracked by a trace
- In response to some of these operations, an additional operation is queued to be executed, but its execution is asynchronous
- We can track this subsequent operation with a trace as well
- We would like to associate the trace for the subsequent operations with the first trace, but we cannot predict when the subsequent operations will start
- We need to associate these two traces, so we will use a span link
- You can link the last span from the first trace to the first span in the second trace
- Now, they are causally associated with one another
- Links are optional but serve as a good way to associate trace spans with one another

Span Status

- Each span has a status
- The three possible values are:
    - `Unset`
    - `Error`
    - `Ok`
- The default value is `Unset`
- A span status that is `Unset` means that the operation it tracked successfully completed without an error
- When a span status is `Error`, then that means some error occurred in the operation it tracks
- When a span status is `Ok`, then that means the span was explicitly marked as error-free by the developer of an application
- Although this is unintuitive, it’s not required to set a span status as `Ok` when a span is known to have completed without error, as this is covered by `Unset`
- What `Ok` does is represent an unambiguous “final call” on the status of a span that has been explicitly set by a user
- This is helpful in any situation where a developer wishes for there to be no other interpretation of a span other than “successful”
- To reiterate:
    - `Unset` represents a span that completed without an error
    - `Ok` represents when a developer explicitly marks a span as successful
    - In most cases, it is not necessary to explicitly mark a span as `Ok`

Span Kind

- When a span is created, it is one of `Client`, `Server`, `Internal`, `Producer`, or `Consumer`
- This **span kind** provides a hint to the tracing backend as to how the trace should be assembled
- According to the OpenTelemetry specification, the parent of a server span is often a remote client span, and the child of a client span is usually a server span
- Similarly, the parent of a consumer span is always a producer and the child of a producer span is always a consumer
- If not provided, the span kind is assumed to be internal
- A **client span** represents a synchronous outgoing remote call such as an outgoing HTTP request or database call
- Note that in this context, “synchronous” does not refer to `async/await`, but to the fact that it is not queued for later processing
- A `server span` represents a synchronous incoming remote call such as an incoming HTTP request or remote procedure call
- `Internal span`s represent operations which do not cross a process boundary (e.g. instrumenting a function call or an Express middleware may use internal spans)
- `Producer spans` represent the creation of a job which may be asynchronously processed later; may be a remote job such as one inserted into a job queue or a local job handled by an event listener
- `Consumer spans` represent the processing of a job created by a producer and may start long after the producer span has already ended

---

- A **metric** is a measurement (of a service) captured at runtime
- The moment of capturing a measurements is known as a **metric event**, which consists not only of the measurement itself, but also the time at which it was captured and associated metadata
-Application and request metrics are important indicators of availability and performance
- Custom metrics can provide insights into how availability indicators impact user experience or the business
- Collected data can be used to alert of an outage or trigger scheduling decisions to scale up a deployment automatically upon high demand

---

- Components that play a part in instrumenting our code using metrics:
    - Meter Provider
    - Meter
    - Metric Exporter
    - Metric Instruments
    - Aggregation
    - Views

---

- A **Meter Provider** (sometimes called `MeterProvider`) is a factory for Meters
- In most applications, a Meter Provider is initialized once and its lifecycle matches the application’s lifecycle
- Meter Provider initialization also includes **Resource** and **Exporter** initialization
- It is typically the first step in metering with OpenTelemetry
- In some language SDKs, a global Meter Provider is already initialized for you

---

- A **Meter** creates _metric instruments_, capturing measurements about a service at runtime
- Meters are created from Meter Providers

---

- **Metric Exporters** send metric data to a consumer
- This consumer can be standard output for debugging during development, the OpenTelemetry Collector, or any open source or vendor backend of your choice

---

- In OpenTelemetry measurements are captured by **metric instruments**
- A metric instrument is defined by:
    - Name
    - Kind
    - Unit (optional)
    - Description (optional)
- The name, unit, and description are chosen by the developer or defined via semantic conventions for common ones like request and process metrics
- The **instrument kind** is one of the following:
    - **Counter:** A value that accumulates over time – you can think of this like an odometer on a car; it only ever goes up
    - **Asynchronous Counter:** Same as the `Counter`, but is collected once for each export
    - Could be used if you don’t have access to the continuous increments, but only to the aggregated value
    - **UpDownCounter:** A value that accumulates over time, but can also go down again
    - An example could be a queue length, it will increase and decrease with the number of work items in the queue
    - **Asynchronous UpDownCounter:** Same as the `UpDownCounter`, but is collected once for each export
    - Could be used if you don’t have access to the continuous changes, but only to the aggregated value (e.g., current queue size)
    - **Gauge:** Measures a current value at the time it is read
    - An example would be the fuel gauge in a vehicle
    - Gauges are synchronous
    - **Asynchronous Gauge:** Same as the Gauge, but is collected once for each export
    - Could be used if you don’t have access to the continuous changes, but only to the aggregated value
    - **Histogram:** A client-side aggregation of values, such as request latencies
    - A histogram is a good choice if you are interested in value statistics (e.g. "How many requests take fewer than 1s?")

---

- In addition to the metric instruments, the concept of **aggregations** is an important one to understand
- An aggregation is a _technique whereby a large number of measurements are combined into either exact or estimated statistics about metric events that took place during a time window_
- The OTLP protocol transports such aggregated metrics
- The OpenTelemetry API provides a default aggregation for each instrument which can be overridden using the Views
- The OpenTelemetry project aims to provide default aggregations that are supported by visualizers and telemetry backends
- Unlike request tracing, which is intended to capture request lifecycles and provide context to the individual pieces of a request, _metrics are intended to provide statistical information in aggregate_
- Some examples of use cases for metrics include:
    - Reporting the total number of bytes read by a service, per protocol type.
    - Reporting the total number of bytes read and the bytes per request.
    - Reporting the duration of a system call.

---

- A **view** provides SDK users with the flexibility to customize the metrics output by the SDK
- You can customize which metric instruments are to be processed or ignored
- You can also customize aggregation and what attributes you want to report on metrics

---

- A log is a recording of an event
- A **log** is a timestamped text record, either structured (recommended) or unstructured, with optional metadata
- Of all telemetry signals, logs have the biggest legacy
- Most programming languages have built-in logging capabilities or well-known, widely used logging libraries
- OpenTelemetry does not define a bespoke API or SDK to create logs
- Instead, OpenTelemetry logs are the existing logs you already have from a logging framework or infrastructure component
- OpenTelemetry SDKs and autoinstrumentation utilize several components to automatically correlate logs with traces
- OpenTelemetry’s support for logs is designed to be fully compatible with what you already have, providing capabilities to wrap those logs with additional context and a common toolkit to parse and manipulate logs into a common format across many different sources

---

- The _OpenTelemetry Collector_ provides several tools to work with logs:
    - Several receivers which parse logs from specific, known sources of log data
    - The `filelogreceiver`, which reads logs from any file and provides features to parse them from different formats or use a regular expression
    - Processors like the `transformprocessor` which lets you parse nested data, flatten nested structures, add/remove/update values, and more
    - Exporters that let you emit log data in a non-OpenTelemetry format
- The first step in adopting OpenTelemetry frequently involves deploying a Collector as a general-purposes logging agent
- In applications, OpenTelemetry logs are created with any logging library or built-in logging capabilities
- When you add autoinstrumentation or activate an SDK, OpenTelemetry will automatically correlate your existing logs with any active trace and span, wrapping the log body with their IDs
- In other words, OpenTelemetry automatically correlates your logs and traces

---

- OpenTelemetry does not technically distinguish between structured and unstructured logs
- You can use any log you have with OpenTelemetry
- However, not all log formats are equally useful:
- Structured logs, in particular, are recommended for production observability because they are easy to parse and analyze at scale
- A **structured log** is a log whose textual format follows a consistent, machine-readable format
- For applications, one of the most common formats is JSON and for infrastructure components, Common Log Format (CLF) is commonly used
- The `filelogreceiver` in the OpenTelemetry Collector contains standardized ways to parse logs like this
- Structured logs are the preferred way to use logs
- Because structured logs are emitted in a consistent format, they are straightforward to parse, which makes them easier to preprocess in an OpenTelemetry Collector, correlate with other data, and ultimate analyze in an Observability backend
- **Unstructured logs** are logs that don’t follow a consistent structure
- They may be more human-readable, and are often used in development
- However, it is not preferred to use unstructured logs for production observability purposes, since they are much more difficult to parse and analyze at scale
- Although it’s possible to parse unstructured logs for analysis purposes, doing this may be more work than switching to structured logging, such as via a standard logging framework in your applications
- A **semistructured log** is a log that does use some self-consistent patterns to distinguish data so that it’s machine-readable, but may not use the same formatting and delimiters between data across different systems
- Although machine-readable, semistructured logs may require several different parsers to allow for analysis at scale

---

- OpenTelemetry logging components (concepts and components that power OpenTelemetry’s logging support):
    - Log Appender / Bridge
    - Logger Provider
    - Logger
    - Log Record Exporter
    - Log Record

---

- As an application developer, the **Logs Bridge API** should not be called by you directly, as it is provided for logging library authors to build log appenders / bridges
- Instead, you just use your preferred logging library and configure it to use a log appender (or log bridge) that is able to emit logs into an OpenTelemetry LogRecordExporter
- OpenTelemetry language SDKs offer this functionality

---

- The Logger Provider is part of the Logs Bridge API and should only be used if you are the author of a logging library
- A **Logger Provider** (sometimes called `LoggerProvider`) is a factory for Loggers
- In most cases, the Logger Provider is initialized once and its lifecycle matches the application’s lifecycle
- Logger Provider initialization also includes Resource and Exporter initialization

---

- The Logger is part of the Logs Bridge API and should only be used if you are the author of a logging library
- A **Logger** creates log records
- Loggers are created from Log Providers

---

- **Log Record Exporters** send log records to a consumer
- This consumer can be standard output for debugging and development-time, the OpenTelemetry Collector, or any open source or vendor backend of your choice

---

- A **log record** represents the recording of an event
- In OpenTelemetry a log record contains two kinds of fields:
    - Named top-level fields of specific type and meaning
    - Resource and attributes fields of arbitrary value and type
- The top-level fields are:
    - Timestamp: Time when the event occurred
    - ObservedTimestamp:	Time when the event was observed
    - TraceId: Request trace ID
    - SpanId: Request span ID
    - TraceFlags: W3C trace flag
    - SeverityText: The severity text (also known as log level)
    - SeverityNumber: Numerical value of the severity
    - Body: The body of the log record
    - Resource: Describes the source of the log
    - InstrumentationScope: Describes the scope that emitted the log
    - Attributes: Additional information about the event

---

_How OpenTelemetry facilitates instrumentation_

- For a system to be observable, it must be instrumented: that is, code from the system’s components must emit signals, such as traces, metrics, and logs
- Using OpenTelemetry, you can instrument your code in two primary ways:
    1. Code-based solutions via official APIs and SDKs for most languages
    2. Zero-code solutions
- **Code-based** solutions allow you to get deeper insight and rich telemetry from your application itself
- They let you use the OpenTelemetry API to generate telemetry from your application, which acts as an essential complement to the telemetry generated by zero-code solutions
- **Zero-code** solutions are great for getting started, or when you can’t modify the application you need to get telemetry out of
- They provide rich telemetry from libraries you use and/or the environment your application runs in
- Another way to think of it is that they provide information about what’s happening at the edges of your application
- You can use both solutions simultaneously
- The following things are also a part of OpenTelemetry:
    - Libraries can leverage the OpenTelemetry API as a dependency, which will have no impact on applications using that library, unless the OpenTelemetry SDK is imported
    - For each of the signals you have several methods at your disposal to create, process, and export them
    - With context propagation built into the implementations, you can correlate signals regardless of where they are generated
    - Resources and Instrumentation Scopes allow grouping of signals, by different entities, like, the host, operating system or K8s cluster
    - Each language-specific implementation of the API and SDK follows the requirements and expectations of the OpenTelemetry specification
    - Semantic Conventions provide a common naming schema that can be used for standardization across code bases and platforms

---

**Essential steps in setting up code-based instrumentation**

- Import the OpenTelemetry API and SDK to your service code
- Configure the OpenTelemetry API
    - In order to create traces or metrics, you’ll need to first create a tracer and/or meter provider
    - It is recommend that the SDK should provide a single default provider for these objects
    - You’ll then get a tracer or meter instance from that provider, and give it a name and version
    - The name you choose here should identify what exactly is being instrumented
    - If you’re writing a library, for example, then you should name it after your library (for example com.example.myLibrary) as this name will namespace all spans or metric events produced
    - It is also recommended that you supply a version string (i.e., semver:1.0.0) that corresponds to the current version of your library or service
- Configure the OpenTelemetry SDK
    - If you’re building a service process, you’ll also need to configure the SDK with appropriate options for exporting your telemetry data to some analysis backend
    - It is recommended that this configuration be handled programmatically through a configuration file or some other mechanism
- Create telemetry data
    - Once you’ve configured the API and SDK, you’ll then be free to create traces and metric events through the tracer and meter objects you obtained from the provider
    - Make use of Instrumentation Libraries for your dependencies – check out the registry or your language’s repository for more information on these
- Export data
    - Once you’ve created telemetry data, you’ll want to send it somewhere
    - OpenTelemetry supports two primary methods of exporting data from your process to an analysis backend, either _directly from a process_ or by _proxying it through the OpenTelemetry Collector_
    - In-process export requires you to import and take a dependency on one or more exporters, libraries that translate OpenTelemetry’s in-memory span and metric objects into the appropriate format for telemetry analysis tools like Jaeger or Prometheus
    - In addition, OpenTelemetry supports a wire protocol known as OTLP, which is supported by all OpenTelemetry SDKs
    - _This protocol can be used to send data to the OpenTelemetry Collector_, a standalone binary process that can be run as a proxy or sidecar to your service instances or run on a separate host
    - _The Collector can then be configured to forward and export this data to your choice of analysis tools_

---

**The main components that make up OpenTelemetry**

- OpenTelemetry is currently made up of several main components:
    - Specification
    - Collector
    - Language-specific API & SDK implementations
        - Instrumentation Libraries
        - Exporters
        - Zero-Code Instrumentation
        - Resource Detectors
        - Cross Service Propagators
        - Samplers
    - Kubernetes operator
    - Function as a Service assets
- **Specification** describes the cross-language requirements and expectations for all implementations
- Beyond a definition of terms, the specification defines the following:
    - **API:** Defines data types and operations for generating and correlating tracing, metrics, and logging data
    - **SDK:** Defines requirements for a language-specific implementation of the API. Configuration, data processing, and exporting concepts are also defined here
    - **Data:** Defines the OpenTelemetry Protocol (OTLP) and vendor-agnostic semantic conventions that a telemetry backend can provide support for
- The **OpenTelemetry Collector** is a vendor-agnostic proxy that can receive, process, and export telemetry data
- It supports receiving telemetry data in multiple formats (for example, OTLP, Jaeger, Prometheus, as well as many commercial/proprietary tools) and sending data to one or more backends
- It also supports processing and filtering telemetry data before it gets exported
- OpenTelemetry also has **language SDKs** that let you use the OpenTelemetry API to generate telemetry data with your language of choice and export that data to a preferred backend
- These SDKs also let you incorporate instrumentation libraries for common libraries and frameworks that you can use to connect to manual instrumentation in your application
- OpenTelemetry supports a broad number of components that generate relevant telemetry data from popular libraries and frameworks for supported languages
- **Exporters** send telemetry to the OpenTelemetry Collector to make sure it’s exported correctly
- _Using the Collector in production environments is a best practice_
- To visualize your telemetry, export it to a backend such as Jaeger, Zipkin, Prometheus, or a vendor-specific backend
- Among exporters, OpenTelemetry Protocol (OTLP) exporters are designed with the OpenTelemetry data model in mind, emitting OTel data without any loss of information
- Zero-code instrumentation: if applicable, a language specific implementation of OpenTelemetry provides a way to instrument your application without touching your source code
- While the underlying mechanism depends on the language, zero-code instrumentation adds the OpenTelemetry API and SDK capabilities to your application
- Additionally, it might add a set of instrumentation libraries and exporter dependencies
- Resource detectors
    - A **resource** represents the entity producing telemetry as resource attributes
    - For example, a process that produces telemetry that is running in a container on Kubernetes has a Pod name, a namespace, and possibly a deployment name
    - You can include all these attributes in the resource
    - The language specific implementations of OpenTelemetry provide resource detection from the OTEL_RESOURCE_ATTRIBUTES environment variable and for many common entities, like process runtime, service, host, or operating system
- **Propagation** is the mechanism that moves data between services and processes
- Although not limited to tracing, propagation allows traces to build causal information about a system across services that are arbitrarily distributed across process and network boundaries
- For the vast majority of the use cases, context propagation happens through instrumentation libraries
- If needed, you can use propagators yourself to serialize and deserialize cross-cutting concerns such as the context of a span and baggage
- **Samplers**
    - Sampling is a process that restricts the amount of traces that are generated by a system
    - Each language-specific implementation of OpenTelemetry offers several head samplers
- **Kubernetes operator**
    - The OpenTelemetry Operator is an implementation of a Kubernetes Operator
    - The operator manages the OpenTelemetry Collector and auto-instrumentation of the workloads using OpenTelemetry

---

- **Semantic conventions** (sometimes called Semantic attributes) specify common names for different kinds of operations and data
- The benefit of using Semantic conventions is in following a common naming scheme that can be standardized across a codebase, libraries, and platforms
- Semantic conventions are available for traces, metrics, logs, and resources

---

- A **resource** represents the entity producing telemetry as resource attributes
- For example, a process producing telemetry that is running in a container on Kubernetes has a process name, a pod name, a namespace, and possibly a deployment name
- All four of these attributes can be included in the resource
- In your observability backend, you can use resource information to better investigate interesting behavior
- For example, if your trace or metrics data indicate latency in your system, you can narrow it down to a specific container, pod, or Kubernetes deployment
- A resource is added to the `TracerProvider` or `MetricProvider` when they are created during initialization
- This association cannot be changed later
- After a resource is added, all spans and metrics produced from a `Tracer` or `Meter` from the provider will have the resource associated with them
- 

## Credits

- https://opentelemetry.io/docs/what-is-opentelemetry/
- https://opentelemetry.io/docs/concepts/observability-primer/
- https://opentelemetry.io/docs/concepts/context-propagation/
- https://opentelemetry.io/docs/concepts/signals/
- https://opentelemetry.io/docs/concepts/signals/traces/
- https://opentelemetry.io/docs/concepts/signals/metrics/
- https://opentelemetry.io/docs/concepts/signals/logs/
- https://opentelemetry.io/docs/concepts/instrumentation/
- https://opentelemetry.io/docs/concepts/instrumentation/code-based/
- https://opentelemetry.io/docs/concepts/components/
- https://opentelemetry.io/docs/concepts/semantic-conventions/
- https://opentelemetry.io/docs/concepts/resources/
- 
