.PHONY: test proto

lint:
	golangci-lint run -v --timeout 12m

test:
	go test ./domain/... ./application/... -coverprofile="coverage.out" -race -v

test.security:
	govulncheck ./...

quality:
	sonar-scanner -D sonar.host.url=${SONAR_HOST_URL} -D sonar.login=${SONAR_LOGIN}

build:
	docker build --build-arg MACHINE=$(MACHINE) --build-arg USER=$(USER) --build-arg PASSWORD=$(PASSWORD) --network host --pull -f build/Dockerfile -t "$(CI_REGISTRY_IMAGE):$(CI_COMMIT_REF_NAME)" .

deploy:
	docker push "$(CI_REGISTRY_IMAGE):$(CI_COMMIT_REF_NAME)"

proto:
	buf generate --template proto/buf.gen.yaml --output proto/ proto
