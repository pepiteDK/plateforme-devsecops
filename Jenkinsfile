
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

                    docker.image('eclipse-temurin:21-jdk').inside(
                        "--user ${uid}:${gid} -e GRADLE_USER_HOME=/gradle-cache -v ${cacheDir}:/gradle-cache"
                    ) {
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

                    docker.image('mcr.microsoft.com/dotnet/sdk:10.0').inside(
                        "--user ${uid}:${gid} -e HOME=/tmp/dotnet-home -e DOTNET_CLI_HOME=/tmp/dotnet-home -e NUGET_PACKAGES=/nuget-cache -v ${cacheDir}:/nuget-cache"
                    ) {
                        dir('src/cartservice') {
                            sh 'dotnet test tests/cartservice.tests.csproj --configuration Release'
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
