clean:
	rm -rf build && mkdir build
run:
	go run main.go
package:
	go build -o ./build/go-socketio .
dockerize:
	make clean
	make package
	docker build -t go-socketio .
publish:
	make dockerize
	docker run --name go_socketio --publish 5555:5555 --network host -d go-socketio