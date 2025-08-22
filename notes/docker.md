# A Primer on Docker

Overview

- Docker is an open platform for developing, shipping, and running applications
- Docker provides the ability to package and run an application in a loosely isolated environment called a container
- The isolation and security lets you run many containers simultaneously on a given host
- Containers are lightweight and contain everything needed to run the application, so you don't need to rely on what's installed on the host
- The container becomes the unit for distributing and testing your application
- Docker is lightweight and fast
- It provides a viable, cost-effective alternative to hypervisor-based virtual machines, so you can use more of your server capacity to achieve your business goals
- Docker is perfect for high density environments and for small and medium deployments where you need to do more with fewer resources

---

Docker architecture

- Docker uses a client-server architecture
- The Docker client talks to the Docker daemon, which does the heavy lifting of building, running, and distributing your Docker containers
- The Docker client and daemon can run on the same system, or you can connect a Docker client to a remote Docker daemon
- The Docker client and daemon communicate using a REST API, over UNIX sockets or a network interface
- Another Docker client is Docker Compose, that lets you work with applications consisting of a set of containers

---

- The Docker daemon (`dockerd`) listens for Docker API requests and manages Docker objects such as images, containers, networks, and volumes
- A daemon can also communicate with other daemons to manage Docker services
- The Docker client (`docker`) is the primary way that many Docker users interact with Docker
- When you use commands such as `docker run`, the client sends these commands to `dockerd`, which carries them out
- The `docker` command uses the Docker API
- The Docker client can communicate with more than one daemon

---

Underlying technology

- Docker is written in the Go programming language
- It also takes advantage of several features of the Linux kernel to deliver its functionality
- Docker uses a technology called `namespaces` to provide the isolated workspace called the container
- When you run a container, Docker creates a set of namespaces for that container
- These namespaces provide a layer of isolation
- Each aspect of a container runs in a separate namespace and its access is limited to that namespace

---

Docker registries

- A Docker registry stores Docker images
- Docker Hub is a public registry that anyone can use, and Docker looks for images on Docker Hub by default
- You can even run your own private registry
- When you use the `docker pull` or `docker run` commands, Docker pulls the required images from your configured registry
- When you use the `docker push` command, Docker pushes your image to your configured registry

---

Docker objects

- When you use Docker, you are creating and using images, containers, networks, volumes, plugins, and other objects
- An _image_ is a read-only template with instructions for creating a Docker container
- Often, an image is based on another image, with some additional customization (e.g. an image is based on the ubuntu image with additional services installed already)
- To build your own image, you create a Dockerfile with a simple syntax for defining the steps needed to create the image and run it
- Each instruction in a Dockerfile creates a layer in the image
- When you change the Dockerfile and rebuild the image, only those layers which have changed are rebuilt
- A _container_ is a runnable instance of an image
- You can create, start, stop, move, or delete a container using the Docker API or CLI
- You can connect a container to one or more networks, attach storage to it, or even create a new image based on its current state
- By default, a container is relatively well isolated from other containers and its host machine
- You can control how isolated a container's network, storage, or other underlying subsystems are from other containers or from the host machine
- A container is defined by its image as well as any configuration options you provide to it when you create or start it
- When a container is removed, any changes to its state that aren't stored in persistent storage disappear

---

`docker run` command

When you run this command, the following happens (assuming you are using the default registry configuration):

- If you don't have the image locally, Docker pulls it from your configured registry, as though you had run docker pull "image" manually
- Docker creates a new container, as though you had run a docker container create command manually
- Docker allocates a read-write filesystem to the container, as its final layer
- This allows a running container to create or modify files and directories in its local filesystem
- Docker creates a network interface to connect the container to the default network, since you didn't specify any networking options
- This includes assigning an IP address to the container
- By default, containers can connect to external networks using the host machine's network connection
- Docker starts the container and executes a command if provided
- You can run the container interactively (`-i` flag) and attach it to your terminal (`-t` flag) and provide input using your keyboard while Docker logs the output to your terminal
- When you run exit to terminate the command, the container stops but isn't removed
- You can start it again or remove it

---

What is a container?

- _Containers_ are isolated processes for each of your app's components (or other software)
- Each component - e.g. a frontend React app, a Python API engine, and a database - runs in its own isolated environment, completely isolated from everything else on your machine
- Containers are:
    - Self-contained: Each container has everything it needs to function with no reliance on any pre-installed dependencies on the host machine
    - Isolated: Since containers are run in isolation, they have minimal influence on the host and other containers, increasing the security of your applications
    - Independent: Each container is independently managed. Deleting one container won't affect any others
    - Portable: Containers can run anywhere! The container that runs on your development machine will work the same way in a data center or anywhere in the cloud
- A virtual machine (VM) is an entire operating system with its own kernel, hardware drivers, programs, and applications
- Spinning up a VM only to isolate a single application is a lot of overhead
- A container is simply an isolated process with all of the files it needs to run
- If you run multiple containers, they all share the same kernel, allowing you to run more applications on less infrastructure

---

Run an example container:

```bash
docker run -d -p 8080:80 docker/welcome-to-docker
```

---

View running containers:

```bash
docker ps
```

- The `docker ps` command will show you only running containers
- To view stopped containers, add the `-a` flag to list all containers: `docker ps -a`

---

- You can stop a container using the `docker stop` command:
    1. Run `docker ps` to get the ID of the container
    2. Provide the container ID or name to the `docker stop` command: `docker stop <the-container-id>`
- When referencing containers by ID, you don't need to provide the full ID
- You only need to provide enough of the ID to make it unique

---

What is an image?

- A _container image_ is a standardized package that includes all of the files, binaries, libraries, and configurations to run a container
- Two important principles of images:
    1. Images are immutable: Once an image is created, it can't be modified; you can only make a new image or add changes on top of it
    2. Container images are composed of layers: Each layer represents a set of file system changes that add, remove, or modify files
- These two principles let you to extend or add to existing images
- You can search for images in your configured registry using the `docker search` command
- Use the `docker pull` command to pull an image from the configured registry
- List your downloaded images using the `docker image ls` command
- The image size represented here reflects the uncompressed size of the image, not the download size of the layers
- List the image's layers using the `docker image history` command
- This command's output shows you all of the layers, their sizes, and the command used to create the layer
- If you add the --no-trunc flag to the command, you will see the full command (difficult to navigate)

---

What is a registry?

- You can store your container images on your computer system or share and use them on another machine
- An _image registry_ is a centralized location for storing and sharing your container images
- It can be either public or private
- Registry and repository are related, but they're not quite the same thing
- A registry is a centralized location that stores and manages container images, whereas a repository is a collection of related container images within a registry
- Each repository contains one or more container images
- Image _element of_ Repository _element of_ Registry

---

What is Docker Compose?

- What if you want to do something more complicated - run databases, message queues, caches, or a variety of other services?
- Do you install everything in a single container? Run multiple containers?
- If you run multiple, how do you connect them all together?
- One best practice for containers is that each container should do one thing and do it well
- While there are exceptions to this rule, avoid the tendency to have one container do multiple things
- You can use multiple `docker run` commands to start multiple containers - you still need to manage networks, all of the flags needed to connect containers to those networks, and more
- And when you're done, cleanup is a little more complicated
- Use Docker Compose to start and stop a multi-container application
- With Docker Compose, you can define all of your containers and their configurations in a single YAML file (`compose.yaml`)
    - It defines all the services that make up your application, along with their configurations
    - Each service specifies its image, ports, volumes, networks, and any other settings necessary for its functionality
- If you include this file in your code repository, anyone that clones your repository can get up and running with a single command
- Compose is a declarative tool - you simply define it and go
- You don't always need to recreate everything from scratch
- Use the `docker compose up` command to start the application
- Use the `docker compose down` command to remove everything
    - By default, volumes aren't automatically removed when you tear down a Compose stack
    - The idea is that you might want the data back if you start the stack again
    - If you do want to remove the volumes, add the `--volumes` flag when running the `docker compose down` command
- If you make a change, run `docker compose up` again and Compose will reconcile the changes in your file and apply them intelligently
- A Dockerfile provides instructions to build a container image while a Compose file defines your running containers
- Quite often, a Compose file references a Dockerfile to build an image to use for a particular service

---

Building images

- You want to keep the image small and focused to increase your security posture, but also need to balance potential tradeoffs, such as caching impacts
- Image layers are the fundamental building blocks of container images
- Container images are composed of layers
- And each of these layers, once created, are immutable
- A base image is a foundation for building other images
- It's possible to use any images as a base image
- However, some images are intentionally created as building blocks, providing a foundation or starting point for an application

Imagle layers

- Each layer in an image contains a set of filesystem changes - additions, deletions, or modifications
- Example image:
    - First layer adds basic commands and a package manager
    - Second layer onstalls a Python runtime and dependency manager
    - Third layer copies in an application's specific requirements.txt file
    - Fourth layer installs that applications specific dependencies
    - Fifth layer copies in the actual source code of the application
- Benefits:
    - Allows layers to be reused between images
    - Makes builds faster
    - Reduces the amount of storage and bandwidth required to distribute the images
- Layers let you extend images of others by reusing their base layers, allowing you to add only the data that your application needs
- You can create new image layers manually using the `docker container commit` command
- However, you’ll rarely create images this way, as you’ll normally use a Dockerfile

Stacking image layers

- Layering is made possible by content-addressable storage and union filesystems:
    1. After each layer is downloaded, it is extracted into its own directory on the host filesystem
    2. When you run a container from an image, a union filesystem is created where layers are stacked on top of each other, creating a new and unified view
    3. When the container starts, its root directory is set to the location of this unified directory, using `chroot`
- When the union filesystem is created, in addition to the image layers, a directory is created specifically for the running container
- This allows the container to make filesystem changes while allowing the original image layers to remain untouched
- This enables you to run multiple containers from the same underlying image

---

Writing a Dockerfile

- A Dockerfile is a text-based document that's used to create a container image
- The `Dockerfile` has no file extension
- It provides instructions to the image builder on the commands to run, files to copy, startup command, and more
- A Dockerfile typically follows these steps:
    1. Determine your base image
    2. Install application dependencies
    3. Copy in any relevant source code and/or binaries
    4. Configure the final image

```bash
FROM python:3.12
WORKDIR /usr/local/app

# Install the application dependencies
COPY requirements.txt ./
RUN pip install --no-cache-dir -r requirements.txt

# Copy in the source code
COPY src ./src
EXPOSE 5000

# Setup an app user so the container doesn't run as the root user
RUN useradd app
USER app

CMD ["uvicorn", "app.main:app", "--host", "0.0.0.0", "--port", "8080"]
```

- `FROM <image>` specifies the base image that the build will extend
- `WORKDIR <path>` specifies the "working directory" or the path in the image where files will be copied and commands executed
- `COPY <host-path> <image-path>` tells the builder to copy files from the host and put them into the container image
- `RUN <command>` tells the builder to run the specified command
- `ENV <name> <value>` sets and environment variable that a running container will use
- `EXPOSE <port-number>` sets configuration on the image that indicates a port the image would like to expose
- `USER <user-or-uid>` sets the default user for all subsequent instructions
- `CMD ["<command>", "<arg1>"] sets the default command a container using this image will run

---

- Containerize new projects quickly with `docker init`
- The `docker init` command will analyze your project and quickly create a Dockerfile, a compose.yaml, and a .dockerignore, helping you get up and going

---

Build, tag, and publish an image

- Building images: process of building an image based on a Dockerfile
- Tagging images: process of giving an image a name, which also determines where the image can be distributed
- Publishing images: process to distribute or share the newly created image using a container registry

Building images

- Most often, images are built using a `Dockerfile`
- The most basic `docker build` command might look like `docker build .`
- The final `.` in the command provides the path or URL to the build context
- At this location, the builder will find the `Dockerfile` and other referenced files
- When you run a build, the builder pulls the base image, if needed, and then runs the instructions specified in the Dockerfile
- With the previous command, the image will have no name, but the output will provide the ID of the image
- With the ID you can start a container, but that name isn't memorable

Tagging images

- Tagging images is the method to provide an image with a memorable name
- However, there is a structure to the name of an image
- A full image name has the following structure: `[HOST[:PORT_NUMBER]/]PATH[:TAG]`
- `Host` is the optional registry hostname where the image is located
- If no host is specified, Docker's public registry at `docker.io` is used by default
- `PORT_NUMBER` is the registry port number if a hostname is provided
- `PATH` is the path of the image, consisting of slash-separated components
- For Docker Hub, the format follows `[NAMESPACE/]REPOSITORY`, where namespace is either a user's or organization's name
- If no namespace is specified, `library` is used, which is the namespace for Docker Official Images
- `TAG` is a custom, human-readable identifier that's typically used to identify different versions or variants of an image
- If no tag is specified, `latest` is used by default
- To tag an image during a build, add the `-t` or `--tag` flag: `docker build -t my-username/my-image .`
- If you've already built an image, you can add another tag to the image by using the `docker image tag` command: `docker image tag my-username/my-image another-username/another-image:v1`

Publishing images

- Once you have an image built and tagged, you're ready to push it to a registry
- Use the `docker push` command: `docker push my-username/my-image`

---

Using the build cache

- When you run the `docker build` command to create a new image, Docker executes each instruction in your Dockerfile, creating a layer for each command and in the order specified
- For each instruction, Docker checks whether it can reuse the instruction from a previous build
- If it finds that you've already executed a similar instruction before, Docker doesn't need to redo it
- Instead, it’ll use the cached result
- This way, your build process becomes faster and more efficient, saving you valuable time and resources
- In order to maximize cache usage and avoid resource-intensive and time-consuming rebuilds, it's important to understand how cache invalidation works
- Here are a few examples of situations that can cause cache to be invalidated:
    - Any changes to the command of a `RUN` instruction invalidates that layer
    - Docker detects the change and invalidates the build cache if there's any modification to a `RUN` command in your Dockerfile
    - Any changes to files copied into the image with the `COPY` or `ADD` instructions
    - Docker keeps an eye on any alterations to files within your project directory
    - Whether it's a change in content or properties like permissions, Docker considers these modifications as triggers to invalidate the cache
- Once one layer is invalidated, all following layers are also invalidated
- If any previous layer, including the base image or intermediary layers, has been invalidated due to changes, Docker ensures that subsequent layers relying on it are also invalidated
- This keeps the build process synchronized and prevents inconsistencies
- When you're writing or editing a Dockerfile, keep an eye out for unnecessary cache misses to ensure that builds run as fast and efficiently as possible

---

- Example: you make a change to the image and the `yarn` dependencies have to be reinstalled
- Is there a way to fix this? It doesn't make much sense to reinstall the same dependencies every time you build, right?
- To fix this, restructure your Dockerfile so that the dependency cache remains valid unless it really needs to be invalidated
- For Node-based applications, dependencies are defined in the `package.json` file
- You'll want to reinstall the dependencies if that file changes, but use cached dependencies if the file is unchanged
- So, start by copying only that file first, then install the dependencies, and finally copy everything else
- Then, you only need to recreate the yarn dependencies if there was a change to the `package.json` file

---

Multi-stage builds

- In a traditional build, all build instructions are executed in sequence, and in a single build container:
    - downloading dependencies,
    - compiling code,
    - and packaging the application
- All those layers end up in your final image
- This approach works, but it leads to bulky images carrying unnecessary weight and increasing your security risks
- Multi-stage builds introduce multiple stages in your `Dockerfile`, each with a specific purpose
- Think of it like the ability to run different parts of a build in multiple different environments, concurrently
- By separating the build environment from the final runtime environment, you can significantly reduce the image size and attack surface
- This is especially beneficial for applications with large build dependencies
- Multi-stage builds are recommended for all types of applications

```bash
# Stage 1: Build Environment
FROM builder-image AS build-stage 
# Install build tools (e.g., Maven, Gradle)
# Copy source code
# Build commands (e.g., compile, package)

# Stage 2: Runtime environment
FROM runtime-image AS final-stage  
#  Copy application artifacts from the build stage (e.g., JAR file)
COPY --from=build-stage /path/in/build/stage /path/to/place/in/final/stage
# Define runtime configuration (e.g., CMD, ENTRYPOINT) 
```

- Notice there are multiple `FROM` statements and a new `AS <stage-name>`
- In addition, the `COPY` statement in the second stage is copying `--from` the previous stage
- The simplified example of a multi-stage build structure using pseudo-code above uses two stages:
    - The build stage uses a base image containing build tools needed to compile your application
    - It includes commands to install build tools, copy source code, and execute build commands
    - The final stage uses a smaller base image suitable for running your application
    - It copies the compiled artifacts (a JAR file, for example) from the build stage
    - Finally, it defines the runtime configuration (using CMD or `ENTRYPOINT`) for starting your application

---

- With multi-stage builds, a Docker build uses one base image for compilation, packaging, and unit tests and then a separate image for the application runtime
- As a result, the final image is smaller in size since it doesn’t contain any development or debugging tools
- By separating the build environment from the final runtime environment, you can significantly reduce the image size and increase the security of your final images

---

Publishing and exposing ports

- 

## Credits

- https://docs.docker.com/get-started/docker-overview/
- https://docs.docker.com/get-started/docker-concepts/the-basics/what-is-a-container/
- https://docs.docker.com/get-started/docker-concepts/the-basics/what-is-an-image/
- https://docs.docker.com/get-started/docker-concepts/the-basics/what-is-a-registry/
- https://docs.docker.com/get-started/docker-concepts/the-basics/what-is-docker-compose/
- https://docs.docker.com/get-started/docker-concepts/building-images/
- https://docs.docker.com/get-started/docker-concepts/building-images/understanding-image-layers/
- https://docs.docker.com/get-started/docker-concepts/building-images/writing-a-dockerfile/
- https://docs.docker.com/get-started/docker-concepts/building-images/build-tag-and-publish-an-image/
- https://docs.docker.com/get-started/docker-concepts/building-images/using-the-build-cache/
- https://docs.docker.com/get-started/docker-concepts/building-images/multi-stage-builds/
- https://docs.docker.com/get-started/docker-concepts/running-containers/publishing-ports/
- 
