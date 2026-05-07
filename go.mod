module github.com/gmcorenet/bundle-security

go 1.26.2

require github.com/gmcorenet/sdk-gmcore-bundle v0.0.0

require (
	github.com/kr/text v0.2.0 // indirect
	gopkg.in/yaml.v3 v3.0.1 // indirect
)

replace (
	github.com/gmcorenet/sdk-gmcore-bundle => ../../sdks/gmcore-bundle
	github.com/gmcorenet/sdk-gmcore-router => ../../sdks/gmcore-router
	github.com/gmcorenet/sdk-gmcore-security => ../../sdks/gmcore-security
	github.com/gmcorenet/sdk-gmcore-session => ../../sdks/gmcore-session
)
