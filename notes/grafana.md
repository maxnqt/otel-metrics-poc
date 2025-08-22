# A Primer on Grafana

- Grafana open Source
    - Open source visualization and analytics software
    - It allows you to query, visualize, alert on, and explore your metrics, logs, and traces no matter where they are stored
- Grafana Loki is an open-source set of components that can be composed into a fully featured logging stack
- Grafana Tempo is an open source, easy-to-use and high-volume distributed tracing backend
- Grafana Mimir is an open source software project that provides a scalable long-term storage for Prometheus
- Grafana Pyroscope is an open source software project for aggregating continuous profiling data
    - Continuous profiling is an observability signal that helps you understand your workload’s resources usage
- Grafana Enterprise is the commercial edition of Grafana that includes additional features not found in the open source version

---

- Observability focuses on understanding the internal state of your systems based on the data they produce, which helps determine if your infrastructure is healthy
- Prometheus is a core technology for monitoring and observability of systems
- The term “Prometheus” is used in different contexts
- Prometheus offers both a robust data model and a query language
- Prometheus is also simple and scalable
- Prometheus as data
    - Prometheus is a technology that collects and stores time series data
    - Time series are fundamental to Prometheus
- Prometheus' data model is arranged into:
    - _metrics_ that consist of a timestamp and a sample, which is the numeric value, such as how many disk bytes have been read or a stock price
    - a set of labels called _dimensions_, for example, job and device
- You can store time series data in any relational database, however, these systems are not developed to store and query large volumes of time series data
- Prometheus and similar software provide tools to compact and optimize time series data
- Counter metric views over time provide some insight into the performance of a system, but it doesn’t provide the full story
- A clearer picture of system performance requires understanding the rate of change that displays how fast the data being written is changing
- To properly, e.g. monitor disk performance, you need to also see spikes in activity that illustrate if and when the system is under load, and whether disk performance is at risk
- PromQL includes a `rate()` function that shows the per-second average rate of increase over 5m (5-minute) intervals
- This view provides a much clearer picture of what’s happening with the system
- A `counter` metric is just one type of metric; it is a number (such as total bytes written) that only increases
- Prometheus also supports the `metric` type gauge, which can increase or decrease
- The third metric type is called a `histogram`, which counts observations and organizes them into configurable groups
- The three pillars of observability are metrics, logs, and traces
- Prometheus supports the metrics pillar
- Prometheus isn’t just a data format; it is also considered an open source systems monitoring and alerting toolkit
- That’s because Prometheus is software, not just data
- Prometheus can scrape metric data from software and infrastructure and store it
- Scraping means that Prometheus software periodically revisits the same endpoint to check for new data
- Prometheus scrapes data from a piece of software instrumented with a client library
- How Prometheus as Data and Prometheus as Software come together
    - Suppose an application uses a Prometheus client to expose metrics
    - One approach to collecting metrics data is to use a URL in the application that points to an endpoint http://localhost:3000/metrics that produces Prometheus metrics data
    - The ‘application metrics are available in an HTTP endpoint
    - The process of recording and transmitting the readings of an application or piece of infrastructure is known as telemetry
    - Telemetry is critical to observability because it helps you understand exactly what’s going on in your infrastructure
    - The metrics introduced previously are telemetry data
    - To get metrics into Grafana, you can use either the Prometheus software or Grafana Alloy to scrape metrics
    - Grafana Alloy collects and forwards the telemetry data to open-source deployments of the Grafana Stack, Grafana Cloud, or Grafana Enterprise, where your data can be analyze
    - For example, you can configure Grafana Alloy to pull the data from the application every five seconds and send the results to Grafana Cloud
- Metrics data is only one type of telemetry data; the other kinds are logs and traces
- Using Grafana Alloy can be a great option to send telemetry data because as you scale your observability practices to include logs and traces, which Grafana Alloy also supports, you’ve got a solution already in place

--- 

- A Grafana dashboard consists of panels displaying data in beautiful graphs, charts, and other visualizations
- These panels are created using components that transform raw data from a data source into visualizations
- The process involves passing data through three gates: a plugin, a query, and an optional transformation
- A data source refers to any entity that consists of data
    - It can be an SQL database, Grafana Loki, Grafana Mimir, or a JSON-based API
    - It can even be a basic CSV file
    - The first step in creating a dashboard visualization is selecting the data source that contains the data you need
    - It can be difficult to understand the distinctions between different data sources as each possesses its own structure and requires different query methods
    - However, in dashboards, you can see different data sources visualized in one single view, making it easier to understand your data overall
- A Grafana plugin is software that adds new capabilities to Grafana
- They come in many types, but right now we’ll address data source plugins
    - The job of a Grafana data source plugin is to take a query you want answered, retrieve the data from the data source, and reconcile the differences between the data model of the data source and the data model of Grafana dashboards
    - It does this using a unified data structure called a data frame
    - The data coming into the plugin from the data source might be in many different formats (such as JSON, rows and columns, or CSV), but when it leaves the plugin and moves through the rest of the gates toward a visualization, it’s always in data frames
- Queries allow you to reduce the entirety of your data to a specific dataset, providing a more manageable visualization
    - They help answer questions you have about system and operational processes
    - When working with data sources, it’s crucial to recognize that each one has its own distinct query language
    - For example, Prometheus data sources utilize PromQL, while LogQL is used for logs, and particular databases employ SQL
    - A query is the foundation of every visualization in Grafana, and a dashboard might use a range of query languages
- When the data format in a visualization doesn’t meet your requirements, you can apply a transformation that manipulates the data returned by a query
- You might not need to transform data when you’re first starting out, but they’re powerful and worth mentioning
- Transforming data is useful in the following kinds of situations:
    - You want to combine two fields together, for example, concatenating Given Name and Family Name into a Full Name field
    - You have CSV data (all text), and you want to convert a field type (such as parsing a date or a number out of a string)
    - You want to filter, join, merge, or perform other SQL-like operations that might not be supported by the underlying data source or query language
- You can have as many transformations as you want, just like queries
- You can chain together a series of transformations that make a change to a data type, filter results, organize columns, and sort the result into one data pipeline
- Every time the dashboard is refreshed, the transformation applies to the latest data from the data source
- After the data is sourced, queried, and transformed, it passes to a panel, which is the final gate in the journey to a Grafana visualization
- A panel is a container that displays the visualization and provides you with various controls to manipulate it
    - The panel configuration is where you specify how you want to see the data
    - The panel options let you customize many aspects of the visualization and the options differ based on which visualization you select
    - Panels also contain queries that specify the data the panel is visualizing

---

- 

## Credits

- [https://grafana.com/docs/grafana/latest/fundamentals/](https://grafana.com/docs/grafana/latest/fundamentals/)
- [https://grafana.com/docs/grafana/latest/fundamentals/intro-to-prometheus/](https://grafana.com/docs/grafana/latest/fundamentals/intro-to-prometheus/)
- [https://grafana.com/docs/grafana/latest/fundamentals/dashboards-overview/](https://grafana.com/docs/grafana/latest/fundamentals/dashboards-overview/)
- [https://grafana.com/docs/grafana/latest/fundamentals/timeseries/](https://grafana.com/docs/grafana/latest/fundamentals/timeseries/)
- []()
