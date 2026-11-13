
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
                dir('src/adservice') {
                    sh './gradlew test --rerun-tasks --no-daemon'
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
