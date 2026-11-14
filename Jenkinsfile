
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
