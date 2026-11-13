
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
        sh '''
            docker run --rm \
                --user 984:981 \
                -e GRADLE_USER_HOME=/tmp/gradle-home \
                -v "$WORKSPACE/src/adservice:/workspace" \
                -w /workspace \
                eclipse-temurin:21-jdk \
                ./gradlew test --rerun-tasks --no-daemon
        '''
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
