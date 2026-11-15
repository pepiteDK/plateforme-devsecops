
pipeline {
    // Déclenchement d'une nouvelle execution du pipeline
    agent any

    options {
        skipDefaultCheckout(true)
    }

    stages {

        stage('Checkout GitHub') {
            steps {
                checkout scm
            }
        }

        stage('Tests unitaires - Adservice') {
            steps {
                script {
                    def uid = sh(script: 'id -u', returnStdout: true).trim()
                    def gid = sh(script: 'id -g', returnStdout: true).trim()
                    def cacheDir = "${env.JENKINS_HOME}/gradle-cache-adservice"

                    sh "mkdir -p ${cacheDir}"

                    def dockerArgs = "--user ${uid}:${gid} -e GRADLE_USER_HOME=/gradle-cache -v ${cacheDir}:/gradle-cache"

                    docker.image('eclipse-temurin:21-jdk').inside(dockerArgs) {
                        dir('src/adservice') {
                            sh './gradlew test classes --rerun-tasks --no-daemon'
                        }
                    }
                }
            }
        }

        stage('Tests unitaires - Cartservice') {
            steps {
                script {
                    def uid = sh(script: 'id -u', returnStdout: true).trim()
                    def gid = sh(script: 'id -g', returnStdout: true).trim()
                    def cacheDir = "${env.JENKINS_HOME}/nuget-cache-cartservice"

                    sh "mkdir -p ${cacheDir}"

                    def dockerArgs = "--user ${uid}:${gid} -e HOME=/tmp/dotnet-home -e DOTNET_CLI_HOME=/tmp/dotnet-home -e NUGET_PACKAGES=/nuget-cache -v ${cacheDir}:/nuget-cache"

                    docker.image('mcr.microsoft.com/dotnet/sdk:10.0').inside(dockerArgs) {
                        dir('src/cartservice') {
                            sh 'dotnet test tests/cartservice.tests.csproj --configuration Release'
                        }
                    }
                }
            }
        }

        stage('Tests unitaires - Checkoutservice') {
            steps {
                script {
                    def uid = sh(script: 'id -u', returnStdout: true).trim()
                    def gid = sh(script: 'id -g', returnStdout: true).trim()
                    def cacheDir = "${env.JENKINS_HOME}/go-cache-checkoutservice"

                    sh "mkdir -p ${cacheDir}"

                    def dockerArgs = "--user ${uid}:${gid} -e HOME=/tmp/go-home -e GOPATH=/go -e GOMODCACHE=/go/pkg/mod -e GOCACHE=/tmp/go-build-cache -v ${cacheDir}:/go/pkg/mod"

                    docker.image('golang:1.27.1').inside(dockerArgs) {
                        dir('src/checkoutservice') {
                            sh 'go test -count=1 ./...'
                        }
                    }
                }
            }
        }

        stage('Tests unitaires - Currencyservice') {
            steps {
                script {
                    def uid = sh(script: 'id -u', returnStdout: true).trim()
                    def gid = sh(script: 'id -g', returnStdout: true).trim()
                    def cacheDir = "${env.JENKINS_HOME}/npm-cache-currencyservice"

                    sh "mkdir -p ${cacheDir}"

                    def testImage = docker.build(
                        'currency-test:latest',
                        '-f src/currencyservice/test/Dockerfile.test .'
                    )

                    def dockerArgs = "--user ${uid}:${gid} -e HOME=/tmp/npm-home -e npm_config_cache=/npm-cache -v ${cacheDir}:/npm-cache"

                    testImage.inside(dockerArgs) {
                        dir('src/currencyservice/test') {
                            sh 'npm ci'
                            sh 'npm test'
                        }
                    }
                }
            }
        }

        stage('Tests unitaires - Emailservice') {
            steps {
                script {
                    def uid = sh(script: 'id -u', returnStdout: true).trim()
                    def gid = sh(script: 'id -g', returnStdout: true).trim()

                    def testImage = docker.build(
                        'emailservice-test:latest',
                        '-f src/emailservice/test/Dockerfile.test .'
                    )

                    def dockerArgs = "--user ${uid}:${gid} -e HOME=/tmp/python-home"

                    testImage.inside(dockerArgs) {
                        dir('src/emailservice/test') {
                            sh 'python -m pytest src/emailservice/test/test_email_server.py -v'
                        }
                    }
                }
            }
        }

        stage('Analyse SonarQube') {
            steps {
                script {
                    def scannerHome = tool 'SonarScanner'

                    withSonarQubeEnv('SonarQube') {
                        sh "${scannerHome}/bin/sonar-scanner"
                    }
                }
            }
        }
    }
}
