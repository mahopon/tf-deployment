build:
	rm /Users/mahopon/bin/tf-deployment
	go build -o tf-deployment .
	mv tf-deployment /Users/mahopon/bin/tf-deployment
