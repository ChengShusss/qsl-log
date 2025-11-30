FROM ubuntu:22.04
RUN apt-get update && apt-get install -y libc6

# Set the working directory in the container
WORKDIR /app

# Copy the compiled backend binary
COPY target/qsl-log-backend ./

# Copy the add-user binary
COPY target/add-user ./

# Copy the frontend dist directory
COPY target/dist ./dist

# Create the data directory for database storage
RUN mkdir -p /app/data

# Expose port 3000 for the application
EXPOSE 3000

# Set the entrypoint to the backend binary
CMD ["./qsl-log-backend"]
