FROM golang:1.24.1

COPY build/go-socketio .
ENV GIN_MODE=release
EXPOSE 5555
ENTRYPOINT [ "./go-socketio" ]