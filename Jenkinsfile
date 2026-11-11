pipeline {
    agent any

    stages {

        stage('Checkout GitHub') {
            steps {
                echo 'Recuperation du code source...'

                git branch: 'main',
                    credentialsId: 'github-token',
                    url: 'https://github.com/pepiteDK/plateforme-devsecops.git'
            }
        }

        stage('Analyse SonarQube') {
            steps {
                script {
                    def scannerHome = tool 'SonarScanner'

                    withSonarQubeEnv('SonarQube') {
                        sh "${scannerHome}/bin/sonar-scanner -Dsonar.projectKey=plateforme-devsecops -Dsonar.projectName=Plateforme-DevSecOps -Dsonar.projectVersion=1.0 -Dsonar.sources=src -Dsonar.sourceEncoding=UTF-8"
                    }
                }
            }
        }
    }
}