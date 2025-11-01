test:
	go run github.com/onsi/ginkgo/v2/ginkgo -r -p --randomize-all --keep-going

fetch-results:
	mkdir -p results
	curl -o results/results.tar.gz https://onsi-godot.s3.us-east-1.amazonaws.com/results.tar.gz
	tar -xzf results/results.tar.gz -C results
	rm results/results.tar.gz