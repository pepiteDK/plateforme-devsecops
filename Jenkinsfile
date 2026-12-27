
// Microservices a conteneuriser : [nom de l'image, dossier contenant le Dockerfile]
// (liste de listes parcourue par index : compatible avec l'execution des pipelines Jenkins)
SERVICES = [
    ['adservice',             'src/adservice'],
    ['cartservice',           'src/cartservice/src'],
    ['checkoutservice',       'src/checkoutservice'],
    ['currencyservice',       'src/currencyservice'],
    ['emailservice',          'src/emailservice'],
    ['frontend',              'src/frontend'],
    ['loadgenerator',         'src/loadgenerator'],
    ['paymentservice',        'src/paymentservice'],
    ['productcatalogservice', 'src/productcatalogservice'],
    ['recommendationservice', 'src/recommendationservice'],
    ['shippingservice',       'src/shippingservice'],
]

// Analyse du depot avec Trivy (mode fichiers), puis verrou ci/trivy_gate.py.
//   nom        : prefixe des rapports (trivy-depot/<nom>-trivy.json et .txt)
//   scanners   : options Trivy (--scanners ...)
//   optionsGate: options du verrou (--misconfig, --secrets)
// Les dossiers produits par les builds precedents (dependances installees, sorties
// de compilation, rapports) sont ignores : seuls les fichiers du depot sont analyses.
def trivyDepot(String nom, String scanners, String optionsGate) {
    def uid = sh(script: 'id -u', returnStdout: true).trim()
    def gid = sh(script: 'id -g', returnStdout: true).trim()
    def trivyCache = "${env.JENKINS_HOME}/trivy-cache"
    def ignores = ['**/node_modules', '**/build', '**/.gradle', '**/bin', '**/obj',
                   '**/TestResults', '**/tools', '**/coverage', '**/coverage-integration',
                   '.scannerwork', '**/.sonarqube', 'trivy-reports', 'trivy-depot', '.git']
                  .collect { "--skip-dirs '${it}'" }.join(' ')

    sh "mkdir -p ${trivyCache} trivy-depot && rm -f trivy-depot/${nom}-*"
    // Trace dans le log des exceptions actives (identifiants listes dans .trivyignore.yaml)
    sh 'echo "Exceptions .trivyignore.yaml actives :"; grep -E "^[[:space:]]*- id:" .trivyignore.yaml || echo "  aucune"'
    def trivy = "docker run --rm --user ${uid}:${gid} -e HOME=/tmp " +
                "-v ${trivyCache}:/cache -v ${env.WORKSPACE}:/depot:ro " +
                "-v ${env.WORKSPACE}/trivy-depot:/reports ${env.TRIVY_IMAGE}"

    // Exceptions acceptees, ciblees et datees : .trivyignore.yaml (vide en temps normal)
    sh "${trivy} fs --cache-dir /cache --quiet --timeout 30m ${scanners} ${ignores} " +
       "--ignorefile /depot/.trivyignore.yaml " +
       "--format json --output /reports/${nom}-trivy.json /depot"
    sh "${trivy} convert --format table --output /reports/${nom}-trivy.txt /reports/${nom}-trivy.json"
    archiveArtifacts artifacts: "trivy-depot/${nom}-*", fingerprint: true
    sh "python3 ci/trivy_gate.py ${optionsGate} trivy-depot/${nom}-trivy.json"
}

pipeline {
    agent any

    environment {
        // Compte Docker Hub qui recevra les images (etape de publication)
        DOCKERHUB_USER = 'diakhala'
        // Version de Trivy figee volontairement : ne jamais utiliser "latest" pour un
        // outil de securite (en mars 2026, des images Trivy compromises ont ete publiees
        // sous des tags existants et sous "latest").
        TRIVY_IMAGE = 'aquasec/trivy:0.77.0'
        // Seuil CVSS du verrou Trivy (ci/trivy_gate.py) : une vulnerabilite de score
        // >= CVSS_SEUIL ayant un correctif bloque le pipeline. 4.0 = debut de la
        // tranche MEDIUM (CVSS v3 : LOW < 4.0 <= MEDIUM < 7.0 <= HIGH < 9.0 <= CRITICAL).
        CVSS_SEUIL = '4.0'
        // "mesure" : vulnerabilites >= seuil affichees sans bloquer (sauf CRITICAL
        // corrigeables, toujours bloquantes) ; "bloquant" : verrou complet.
        CVSS_MODE = 'bloquant'
        // Registre d'images prive (Docker Registry sur venus, /opt/registre) : les
        // images validees y sont publiees ; les noeuds du cluster les y telechargent.
        // Joignable uniquement depuis venus et le reseau des VM, en HTTPS (autorite de
        // certification interne), avec un compte (identifiant Jenkins « registre »).
        REGISTRE = '192.168.122.1:5000/boutique'
    }

    options {
        skipDefaultCheckout(true)
    }

    stages {

        // 1. Récupération du code source
        stage('Checkout GitHub') {
            steps {
                script {
                    // skipDefaultCheckout(true) : Jenkins ne remplit pas GIT_BRANCH tout seul.
                    // On recupere la branche dans le resultat de checkout (ex. origin/main),
                    // utilisee par le stage « Declenchement du CD ».
                    def scmVars = checkout scm
                    env.BRANCHE = scmVars.GIT_BRANCH ?: ''
                    echo "Branche construite : ${env.BRANCHE}"
                }
            }
        }

        // Securite des le depart (shift-left) : le depot est analyse avant toute
        // compilation ou tout test. Trivy tourne dans un conteneur et ne voit le depot
        // qu'en lecture seule (:ro). Les rapports sont archives dans les artefacts.

        // IaC et secrets : Dockerfiles, manifestes Kubernetes, kustomize, Jenkinsfile...
        // Echec si une erreur de configuration HIGH ou CRITICAL, ou un secret, est trouve.
        stage('Scan IaC et secrets du depot') {
            steps {
                script {
                    trivyDepot('iac', '--scanners misconfig,secret', '--misconfig --secrets')
                }
            }
        }

        // Dependances (SCA) : go.mod/go.sum, package-lock.json, requirements.txt...
        // Echec si une vulnerabilite CRITICAL ayant un correctif disponible est trouvee.
        stage('Scan des dependances du depot') {
            steps {
                script {
                    trivyDepot('dependances', '--scanners vuln', '')
                }
            }
        }

        // 2. Tests unitaires - Adservice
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
                            sh './gradlew test classes jacocoTestReport --rerun-tasks --no-daemon'
                        }
                    }
                }
            }
        }

        // 3. Tests unitaires - Cartservice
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
                            sh 'rm -rf TestResults/unit'
                            sh 'dotnet test tests/cartservice.tests.csproj --configuration Release --filter "Category=Unit" --collect:"XPlat Code Coverage" --results-directory TestResults/unit -- DataCollectionRunSettings.DataCollectors.DataCollector.Configuration.Format=opencover'
                        }
                    }
                }
            }
        }

        // 4. Tests unitaires - Checkoutservice
        stage('Tests unitaires - Checkoutservice') {
            steps {
                script {
                    def uid = sh(script: 'id -u', returnStdout: true).trim()
                    def gid = sh(script: 'id -g', returnStdout: true).trim()
                    def cacheDir = "${env.JENKINS_HOME}/go-cache-checkoutservice"

                    sh "mkdir -p ${cacheDir}"

                    def dockerArgs = "--user ${uid}:${gid} -e HOME=/tmp/go-home -e GOPATH=/go -e GOMODCACHE=/go/pkg/mod -e GOCACHE=/tmp/go-build-cache -v ${cacheDir}:/go/pkg/mod"

                    docker.image('golang:1.27.5').inside(dockerArgs) {
                        dir('src/checkoutservice') {
                            sh 'go test -count=1 -coverprofile=coverage.out ./...'
                        }
                    }
                }
            }
        }

        // 5. Tests unitaires - Currencyservice
        stage('Tests unitaires - Currencyservice') {
            steps {
                script {
                    def uid = sh(script: 'id -u', returnStdout: true).trim()
                    def gid = sh(script: 'id -g', returnStdout: true).trim()
                    def cacheDir = "${env.JENKINS_HOME}/npm-cache-currencyservice"

                    sh "mkdir -p ${cacheDir}"

                    def testImage = docker.build(
                        'currency-test:latest',
                        '-f src/currencyservice/test/Dockerfile.test src/currencyservice'
                    )

                    def dockerArgs = "--user ${uid}:${gid} -e HOME=/tmp/npm-home -e npm_config_cache=/npm-cache -v ${cacheDir}:/npm-cache"

                    testImage.inside(dockerArgs) {
                        dir('src/currencyservice') {
                            // --ignore-scripts : pas de compilation de modules natifs (inutiles aux tests)
                            sh 'npm ci --ignore-scripts'
                            sh 'npm test -- --coverage --coverageReporters=lcov --coverageReporters=text-summary'
                            // Chemins absolus dans lcov.info pour que SonarQube retrouve les fichiers
                            sh 'sed -i "s#^SF:\\([^/]\\)#SF:$(pwd)/\\1#" coverage/lcov.info'
                        }
                    }
                }
            }
        }

        // 6. Tests unitaires - Emailservice
        stage('Tests unitaires - Emailservice') {
            steps {
                script {
                    def uid = sh(script: 'id -u', returnStdout: true).trim()
                    def gid = sh(script: 'id -g', returnStdout: true).trim()

                    def testImage = docker.build(
                        'emailservice-test:latest',
                        '-f src/emailservice/test/Dockerfile.test src/emailservice'
                    )

                    def dockerArgs = "--user ${uid}:${gid} -e HOME=/tmp/python-home"

                    testImage.inside(dockerArgs) {
                        dir('src/emailservice') {
                            sh 'python -m pytest test/test_email_server.py -v --cov=. --cov-report=xml:coverage.xml'
                        }
                    }
                }
            }
        }

        // 7. Tests unitaires - Frontend
        stage('Tests unitaires - Frontend') {
            steps {
                script {
                    def uid = sh(script: 'id -u', returnStdout: true).trim()
                    def gid = sh(script: 'id -g', returnStdout: true).trim()
                    def cacheDir = "${env.JENKINS_HOME}/go-cache-frontend"

                    sh "mkdir -p ${cacheDir}"

                    def dockerArgs = "--user ${uid}:${gid} -e HOME=/tmp/go-home -e GOPATH=/go -e GOMODCACHE=/go/pkg/mod -e GOCACHE=/tmp/go-build-cache -v ${cacheDir}:/go/pkg/mod"

                    docker.image('golang:1.27.5').inside(dockerArgs) {
                        dir('src/frontend') {
                            sh 'go test -count=1 -coverprofile=coverage.out ./...'
                        }
                    }
                }
            }
        }

        // 8. Tests unitaires - Loadgenerator
        stage('Tests unitaires - Loadgenerator') {
            steps {
                script {
                    def uid = sh(script: 'id -u', returnStdout: true).trim()
                    def gid = sh(script: 'id -g', returnStdout: true).trim()

                    def testImage = docker.build(
                        'loadgenerator-test:latest',
                        '-f src/loadgenerator/test/Dockerfile.test src/loadgenerator'
                    )

                    def dockerArgs = "--user ${uid}:${gid} -e HOME=/tmp/python-home"

                    testImage.inside(dockerArgs) {
                        dir('src/loadgenerator') {
                            sh 'python -m pytest test/test_locustfile.py -v --cov=. --cov-report=xml:coverage.xml'
                        }
                    }
                }
            }
        }

        // 9. Tests unitaires - Paymentservice
        stage('Tests unitaires - Paymentservice') {
            steps {
                script {
                    def uid = sh(script: 'id -u', returnStdout: true).trim()
                    def gid = sh(script: 'id -g', returnStdout: true).trim()
                    def cacheDir = "${env.JENKINS_HOME}/npm-cache-paymentservice"

                    sh "mkdir -p ${cacheDir}"

                    def testImage = docker.build(
                        'paymentservice-test:latest',
                        '-f src/paymentservice/test/Dockerfile.test src/paymentservice'
                    )

                    def dockerArgs = "--user ${uid}:${gid} -e HOME=/tmp/npm-home -e npm_config_cache=/npm-cache -v ${cacheDir}:/npm-cache"

                    testImage.inside(dockerArgs) {
                        dir('src/paymentservice') {
                            // --ignore-scripts : pas de compilation de modules natifs (inutiles aux tests)
                            sh 'npm ci --ignore-scripts'
                            sh 'npm test -- --coverage --coverageReporters=lcov --coverageReporters=text-summary'
                            // Chemins absolus dans lcov.info pour que SonarQube retrouve les fichiers
                            sh 'sed -i "s#^SF:\\([^/]\\)#SF:$(pwd)/\\1#" coverage/lcov.info'
                        }
                    }
                }
            }
        }

        // 10. Tests unitaires - Product Catalog Service
        stage('Tests unitaires - Product Catalog Service') {
            steps {
                script {
                    def uid = sh(script: 'id -u', returnStdout: true).trim()
                    def gid = sh(script: 'id -g', returnStdout: true).trim()
                    def cacheDir = "${env.JENKINS_HOME}/go-cache-productcatalogservice"

                    sh "mkdir -p ${cacheDir}"

                    def dockerArgs = "--user ${uid}:${gid} -e HOME=/tmp/go-home -e GOPATH=/go -e GOMODCACHE=/go/pkg/mod -e GOCACHE=/tmp/go-build-cache -v ${cacheDir}:/go/pkg/mod"

                    docker.image('golang:1.27.5').inside(dockerArgs) {
                        dir('src/productcatalogservice') {
                            sh 'go test -count=1 -coverprofile=coverage.out ./...'
                        }
                    }
                }
            }
        }

        // 11. Tests unitaires - Recommendationservice
        stage('Tests unitaires - Recommendationservice') {
            steps {
                script {
                    def uid = sh(script: 'id -u', returnStdout: true).trim()
                    def gid = sh(script: 'id -g', returnStdout: true).trim()

                    def testImage = docker.build(
                        'recommendationservice-test:latest',
                        '-f src/recommendationservice/test/Dockerfile.test src/recommendationservice'
                    )

                    def dockerArgs = "--user ${uid}:${gid} -e HOME=/tmp/python-home"

                    testImage.inside(dockerArgs) {
                        dir('src/recommendationservice') {
                            sh 'python -m pytest test/test_recommendation_server.py -v --cov=. --cov-report=xml:coverage.xml'
                        }
                    }
                }
            }
        }

        // 12. Tests unitaires - Shippingservice
        stage('Tests unitaires - Shippingservice') {
            steps {
                script {
                    def uid = sh(script: 'id -u', returnStdout: true).trim()
                    def gid = sh(script: 'id -g', returnStdout: true).trim()
                    def cacheDir = "${env.JENKINS_HOME}/go-cache-shippingservice"

                    sh "mkdir -p ${cacheDir}"

                    def dockerArgs = "--user ${uid}:${gid} -e HOME=/tmp/go-home -e GOPATH=/go -e GOMODCACHE=/go/pkg/mod -e GOCACHE=/tmp/go-build-cache -v ${cacheDir}:/go/pkg/mod"

                    docker.image('golang:1.27.5').inside(dockerArgs) {
                        dir('src/shippingservice') {
                            sh 'cp test/shippingservice_test.go shippingservice_test.go && go test -count=1 -coverprofile=coverage.out'
                        }
                    }
                }
            }
        }

        // 13. Tests d'intégration - Adservice
        stage('Tests d’intégration - Adservice') {
            steps {
                script {
                    def uid = sh(script: 'id -u', returnStdout: true).trim()
                    def gid = sh(script: 'id -g', returnStdout: true).trim()
                    def cacheDir = "${env.JENKINS_HOME}/gradle-cache-adservice"

                    sh "mkdir -p ${cacheDir}"

                    def dockerArgs = "--user ${uid}:${gid} -e GRADLE_USER_HOME=/gradle-cache -v ${cacheDir}:/gradle-cache"

                    docker.image('eclipse-temurin:21-jdk').inside(dockerArgs) {
                        dir('src/adservice') {
                            sh './gradlew integrationTest jacocoCombinedReport --no-daemon'
                        }
                    }
                }
            }
        }

        // 13. Tests d'intégration - Cartservice
        stage('Tests d’intégration - Cartservice') {
            steps {
                script {
                    def uid = sh(script: 'id -u', returnStdout: true).trim()
                    def gid = sh(script: 'id -g', returnStdout: true).trim()
                    def cacheDir = "${env.JENKINS_HOME}/nuget-cache-cartservice"

                    def dockerArgs = "--user ${uid}:${gid} -e HOME=/tmp/dotnet-home -e DOTNET_CLI_HOME=/tmp/dotnet-home -e NUGET_PACKAGES=/nuget-cache -v ${cacheDir}:/nuget-cache"

                    docker.image('mcr.microsoft.com/dotnet/sdk:10.0').inside(dockerArgs) {
                        dir('src/cartservice') {
                            sh 'rm -rf TestResults/integration'
                            sh 'dotnet test tests/cartservice.tests.csproj --configuration Release --filter "Category=Integration" --collect:"XPlat Code Coverage" --results-directory TestResults/integration -- DataCollectionRunSettings.DataCollectors.DataCollector.Configuration.Format=opencover'
                        }
                    }
                }
            }
        }


        // Tests d'intégration - Checkoutservice
        stage('Tests d’intégration - Checkoutservice') {
            steps {
                script {
                    def uid = sh(script: 'id -u', returnStdout: true).trim()
                    def gid = sh(script: 'id -g', returnStdout: true).trim()
                    def cacheDir = "${env.JENKINS_HOME}/go-cache-checkoutservice"

                    sh "mkdir -p ${cacheDir}"

                    def dockerArgs = "--user ${uid}:${gid} -e HOME=/tmp/go-home -e GOPATH=/go -e GOMODCACHE=/go/pkg/mod -e GOCACHE=/tmp/go-build-cache -v ${cacheDir}:/go/pkg/mod"

                    docker.image('golang:1.27.5').inside(dockerArgs) {
                        dir('src/checkoutservice') {
                            // Tests boîte noire : le binaire du service est compilé puis lancé par les tests
                            sh 'go test -tags=integration -count=1 -v ./test/integration/'
                        }
                    }
                }
            }
        }

        // Tests d'intégration - Currencyservice
        stage('Tests d’intégration - Currencyservice') {
            steps {
                script {
                    def uid = sh(script: 'id -u', returnStdout: true).trim()
                    def gid = sh(script: 'id -g', returnStdout: true).trim()
                    def cacheDir = "${env.JENKINS_HOME}/npm-cache-currencyservice"

                    def dockerArgs = "--user ${uid}:${gid} -e HOME=/tmp/npm-home -e npm_config_cache=/npm-cache -v ${cacheDir}:/npm-cache"

                    // Image et node_modules déjà préparés par le stage des tests unitaires
                    docker.image('currency-test:latest').inside(dockerArgs) {
                        dir('src/currencyservice') {
                            sh 'npm run test:integration -- --coverage --coverageReporters=lcov --coverageReporters=text-summary --coverageDirectory=coverage-integration'
                            sh 'sed -i "s#^SF:\\([^/]\\)#SF:$(pwd)/\\1#" coverage-integration/lcov.info'
                        }
                    }
                }
            }
        }

        // Tests d'intégration - Emailservice
        stage('Tests d’intégration - Emailservice') {
            steps {
                script {
                    def uid = sh(script: 'id -u', returnStdout: true).trim()
                    def gid = sh(script: 'id -g', returnStdout: true).trim()

                    def dockerArgs = "--user ${uid}:${gid} -e HOME=/tmp/python-home"

                    // Image déjà construite par le stage des tests unitaires
                    docker.image('emailservice-test:latest').inside(dockerArgs) {
                        dir('src/emailservice') {
                            sh 'python -m pytest test/integration/test_email_integration.py -v --cov=. --cov-report=xml:coverage-integration.xml'
                        }
                    }
                }
            }
        }

        // Tests d'intégration - Frontend
        stage('Tests d’intégration - Frontend') {
            steps {
                script {
                    def uid = sh(script: 'id -u', returnStdout: true).trim()
                    def gid = sh(script: 'id -g', returnStdout: true).trim()
                    def cacheDir = "${env.JENKINS_HOME}/go-cache-frontend"

                    sh "mkdir -p ${cacheDir}"

                    def dockerArgs = "--user ${uid}:${gid} -e HOME=/tmp/go-home -e GOPATH=/go -e GOMODCACHE=/go/pkg/mod -e GOCACHE=/tmp/go-build-cache -v ${cacheDir}:/go/pkg/mod"

                    docker.image('golang:1.27.5').inside(dockerArgs) {
                        dir('src/frontend') {
                            // Tests boîte noire : le binaire du service est compilé puis lancé par les tests
                            sh 'go test -tags=integration -count=1 -v ./test/integration/'
                        }
                    }
                }
            }
        }

        // Tests d'intégration - Loadgenerator
        stage('Tests d’intégration - Loadgenerator') {
            steps {
                script {
                    def uid = sh(script: 'id -u', returnStdout: true).trim()
                    def gid = sh(script: 'id -g', returnStdout: true).trim()

                    def dockerArgs = "--user ${uid}:${gid} -e HOME=/tmp/python-home"

                    // Image déjà construite par le stage des tests unitaires
                    docker.image('loadgenerator-test:latest').inside(dockerArgs) {
                        dir('src/loadgenerator') {
                            sh 'python -m pytest test/integration/test_locust_integration.py -v --cov=. --cov-report=xml:coverage-integration.xml'
                        }
                    }
                }
            }
        }

        // Tests d'intégration - Paymentservice
        stage('Tests d’intégration - Paymentservice') {
            steps {
                script {
                    def uid = sh(script: 'id -u', returnStdout: true).trim()
                    def gid = sh(script: 'id -g', returnStdout: true).trim()
                    def cacheDir = "${env.JENKINS_HOME}/npm-cache-paymentservice"

                    def dockerArgs = "--user ${uid}:${gid} -e HOME=/tmp/npm-home -e npm_config_cache=/npm-cache -v ${cacheDir}:/npm-cache"

                    // Image et node_modules déjà préparés par le stage des tests unitaires
                    docker.image('paymentservice-test:latest').inside(dockerArgs) {
                        dir('src/paymentservice') {
                            sh 'npm run test:integration -- --coverage --coverageReporters=lcov --coverageReporters=text-summary --coverageDirectory=coverage-integration'
                            sh 'sed -i "s#^SF:\\([^/]\\)#SF:$(pwd)/\\1#" coverage-integration/lcov.info'
                        }
                    }
                }
            }
        }

        // Tests d'intégration - Product Catalog Service
        stage('Tests d’intégration - Product Catalog Service') {
            steps {
                script {
                    def uid = sh(script: 'id -u', returnStdout: true).trim()
                    def gid = sh(script: 'id -g', returnStdout: true).trim()
                    def cacheDir = "${env.JENKINS_HOME}/go-cache-productcatalogservice"

                    sh "mkdir -p ${cacheDir}"

                    def dockerArgs = "--user ${uid}:${gid} -e HOME=/tmp/go-home -e GOPATH=/go -e GOMODCACHE=/go/pkg/mod -e GOCACHE=/tmp/go-build-cache -v ${cacheDir}:/go/pkg/mod"

                    docker.image('golang:1.27.5').inside(dockerArgs) {
                        dir('src/productcatalogservice') {
                            // Tests boîte noire : le binaire du service est compilé puis lancé par les tests
                            sh 'go test -tags=integration -count=1 -v ./test/integration/'
                        }
                    }
                }
            }
        }

        // Tests d'intégration - Recommendationservice
        stage('Tests d’intégration - Recommendationservice') {
            steps {
                script {
                    def uid = sh(script: 'id -u', returnStdout: true).trim()
                    def gid = sh(script: 'id -g', returnStdout: true).trim()

                    def dockerArgs = "--user ${uid}:${gid} -e HOME=/tmp/python-home"

                    // Image déjà construite par le stage des tests unitaires
                    docker.image('recommendationservice-test:latest').inside(dockerArgs) {
                        dir('src/recommendationservice') {
                            sh 'python -m pytest test/integration/test_recommendation_integration.py -v --cov=. --cov-report=xml:coverage-integration.xml'
                        }
                    }
                }
            }
        }

        // Tests d'intégration - Shippingservice
        stage('Tests d’intégration - Shippingservice') {
            steps {
                script {
                    def uid = sh(script: 'id -u', returnStdout: true).trim()
                    def gid = sh(script: 'id -g', returnStdout: true).trim()
                    def cacheDir = "${env.JENKINS_HOME}/go-cache-shippingservice"

                    sh "mkdir -p ${cacheDir}"

                    def dockerArgs = "--user ${uid}:${gid} -e HOME=/tmp/go-home -e GOPATH=/go -e GOMODCACHE=/go/pkg/mod -e GOCACHE=/tmp/go-build-cache -v ${cacheDir}:/go/pkg/mod"

                    docker.image('golang:1.27.5').inside(dockerArgs) {
                        dir('src/shippingservice') {
                            // Tests boîte noire : le binaire du service est compilé puis lancé par les tests
                            sh 'go test -tags=integration -count=1 -v ./test/integration/'
                        }
                    }
                }
            }
        }

        // Fusion des couvertures - Cartservice
        stage('Couverture combinée - Cartservice') {
            steps {
                script {
                    def uid = sh(script: 'id -u', returnStdout: true).trim()
                    def gid = sh(script: 'id -g', returnStdout: true).trim()
                    def cacheDir = "${env.JENKINS_HOME}/nuget-cache-cartservice"

                    def dockerArgs = "--user ${uid}:${gid} -e HOME=/tmp/dotnet-home -e DOTNET_CLI_HOME=/tmp/dotnet-home -e NUGET_PACKAGES=/nuget-cache -v ${cacheDir}:/nuget-cache"

                    docker.image('mcr.microsoft.com/dotnet/sdk:10.0').inside(dockerArgs) {
                        dir('src/cartservice') {
                            sh 'dotnet tool install dotnet-reportgenerator-globaltool --tool-path ./tools --version 5.6.0'
                            sh './tools/reportgenerator "-reports:TestResults/unit/**/coverage.opencover.xml;TestResults/integration/**/coverage.opencover.xml" "-targetdir:TestResults/combined" "-reporttypes:Html;Cobertura;OpenCover"'
                            sh 'ls -lh TestResults/combined/'
                        }
                    }
                }
            }
        }


        // Analyse SonarQube - Cartservice (C#)
        // Le code C# ne peut etre analyse que par SonarScanner for .NET : Cartservice
        // a donc son propre projet SonarQube (plateforme-devsecops-cartservice).
        // Le projet principal (stage suivant) analyse les 10 autres services.
        stage('Analyse SonarQube - Cartservice') {
            steps {
                script {
                    def uid = sh(script: 'id -u', returnStdout: true).trim()
                    def gid = sh(script: 'id -g', returnStdout: true).trim()
                    def nugetCache = "${env.JENKINS_HOME}/nuget-cache-cartservice"
                    def sonarCache = "${env.JENKINS_HOME}/sonar-cache-cartservice"

                    // Cree par l'utilisateur Jenkins (evite un dossier appartenant a root)
                    sh "mkdir -p ${sonarCache}"

                    // Supprime les rapports d'analyse des builds precedents : la verification du
                    // Quality Gate doit lire le report-task.txt de CETTE analyse, et d'aucune autre.
                    sh 'rm -rf .scannerwork src/cartservice/.sonarqube'

                    // --network host : le conteneur joint SonarQube a la meme adresse que Jenkins
                    // SONAR_USER_HOME : cache du scanner et du JRE telecharge depuis SonarQube
                    def dockerArgs = "--network host --user ${uid}:${gid} -e HOME=/tmp/dotnet-home -e DOTNET_CLI_HOME=/tmp/dotnet-home -e NUGET_PACKAGES=/nuget-cache -v ${nugetCache}:/nuget-cache -e SONAR_USER_HOME=/sonar-cache -v ${sonarCache}:/sonar-cache"

                    withSonarQubeEnv('SonarQube') {
                        docker.image('mcr.microsoft.com/dotnet/sdk:10.0').inside(dockerArgs) {
                            dir('src/cartservice') {
                                sh 'dotnet tool install dotnet-sonarscanner --tool-path ./tools'
                                // Rapports de couverture transmis au scanner (verification dans les logs)
                                sh 'ls -l TestResults/unit/*/coverage.opencover.xml TestResults/integration/*/coverage.opencover.xml'
                                // URL et token fournis par withSonarQubeEnv (variables d'environnement,
                                // jamais ecrits dans le Jenkinsfile ni affiches dans les logs)
                                sh '''
                                    ./tools/dotnet-sonarscanner begin \
                                        /k:"plateforme-devsecops-cartservice" \
                                        /n:"Plateforme-DevSecOps - Cartservice" \
                                        /v:"1.0" \
                                        /d:sonar.host.url="$SONAR_HOST_URL" \
                                        /d:sonar.token="$SONAR_AUTH_TOKEN" \
                                        /d:sonar.cs.opencover.reportsPaths="TestResults/unit/**/coverage.opencover.xml,TestResults/integration/**/coverage.opencover.xml" \
                                        /d:sonar.exclusions="**/TestResults/**,**/tools/**"
                                '''
                                sh 'dotnet build cartservice.sln --configuration Release'
                                sh './tools/dotnet-sonarscanner end /d:sonar.token="$SONAR_AUTH_TOKEN"'
                            }
                        }

                        // Verrou qualite : Jenkins interroge l'API SonarQube et arrete le pipeline
                        // si le Quality Gate Cartservice n'est pas OK (voir ci/quality_gate.py).
                        sh 'python3 ci/quality_gate.py src/cartservice/.sonarqube/out/.sonar/report-task.txt 600'
                    }
                }
            }
        }

        // 20. Analyse SonarQube
        stage('Analyse SonarQube') {
            steps {
                script {
                    def scannerHome = tool 'SonarScanner'

                    withSonarQubeEnv('SonarQube') {
                        sh "${scannerHome}/bin/sonar-scanner"

                        // Verrou qualite : Jenkins interroge l'API SonarQube et arrete le pipeline
                        // si le Quality Gate du projet principal n'est pas OK (voir ci/quality_gate.py).
                        sh 'python3 ci/quality_gate.py .scannerwork/report-task.txt 600'
                    }
                }
            }
        }

        // 5. Conteneurisation : construction des images Docker des 11 microservices
        // (atteint seulement si les deux Quality Gates SonarQube sont OK)
        stage('Construction des images Docker') {
            steps {
                script {
                    def commit = sh(script: 'git rev-parse --short HEAD', returnStdout: true).trim()
                    // Tag unique et tracable : numero de build Jenkins + commit Git
                    env.IMAGE_TAG = "${env.BUILD_NUMBER}-${commit}"
                    echo "Tag des images : ${env.IMAGE_TAG}"

                    for (int i = 0; i < SERVICES.size(); i++) {
                        def name = SERVICES[i][0]
                        def context = SERVICES[i][1]
                        sh "docker build -t ${env.DOCKERHUB_USER}/${name}:${env.IMAGE_TAG} ${context}"
                    }
                }
            }
        }

        // 6. Securite : scan des images avec Trivy
        // Echec si une vulnerabilite CRITICAL ayant un correctif disponible est trouvee.
        // Rapport complet (toutes severites) archive dans Jenkins pour chaque image.
        stage('Scan des images - Trivy') {
            steps {
                script {
                    def uid = sh(script: 'id -u', returnStdout: true).trim()
                    def gid = sh(script: 'id -g', returnStdout: true).trim()
                    def trivyCache = "${env.JENKINS_HOME}/trivy-cache"

                    // Dossiers crees par l'utilisateur Jenkins (evite des fichiers appartenant a root)
                    sh "mkdir -p ${trivyCache} trivy-reports && rm -f trivy-reports/*"

                    // L'image est exportee en archive puis analysee par Trivy dans un conteneur :
                    // Trivy n'a pas acces au socket Docker (donc pas de controle sur l'hote).
                    def trivy = "docker run --rm --user ${uid}:${gid} -e HOME=/tmp " +
                                "-v ${trivyCache}:/cache -v ${env.WORKSPACE}/trivy-reports:/reports " +
                                "-v ${env.WORKSPACE}/.trivyignore.yaml:/trivyignore.yaml:ro " +
                                "${env.TRIVY_IMAGE}"

                    def echecs = []
                    for (int i = 0; i < SERVICES.size(); i++) {
                        def name = SERVICES[i][0]
                        def image = "${env.DOCKERHUB_USER}/${name}:${env.IMAGE_TAG}"
                        sh "docker save ${image} -o trivy-reports/${name}.tar"

                        // Un seul scan par image (vulnerabilites + secrets), rapport JSON complet.
                        // --timeout 30m : le premier scan telecharge aussi la base Java de Trivy
                        // (analyse des .jar), plus long que le delai par defaut de 5 minutes.
                        sh "${trivy} image --cache-dir /cache --quiet --timeout 30m --ignorefile /trivyignore.yaml " +
                           "--scanners vuln,secret --input /reports/${name}.tar " +
                           "--format json --output /reports/${name}-trivy.json"

                        // Version lisible du meme rapport (aucun nouveau scan)
                        sh "${trivy} convert --format table --output /reports/${name}-trivy.txt /reports/${name}-trivy.json"

                        // Verrou de securite : score CVSS >= CVSS_SEUIL avec correctif (voir ci/trivy_gate.py)
                        def code = sh(script: "python3 ci/trivy_gate.py trivy-reports/${name}-trivy.json", returnStatus: true)
                        if (code != 0) {
                            echecs << name
                        }
                        sh "rm -f trivy-reports/${name}.tar"
                    }

                    archiveArtifacts artifacts: 'trivy-reports/*', fingerprint: true

                    if (echecs) {
                        error "Problemes bloquants (seuil CVSS ${env.CVSS_SEUIL}, mode ${env.CVSS_MODE}) dans : ${echecs.join(', ')} (rapports dans les artefacts du build)"
                    }
                    echo "Trivy : aucun probleme bloquant dans les 11 images (seuil CVSS ${env.CVSS_SEUIL}, mode ${env.CVSS_MODE})."
                }
            }
        }

        // 7. Publication : les 11 images, validees par TOUS les controles precedents
        // (tests, Quality Gates, Trivy), sont poussees dans le registre prive.
        // Ce sont exactement les images scannees (meme empreinte) : aucune reconstruction.
        // La liste des empreintes (digests) est archivee : elle prouve quelle image
        // exacte a ete publiee pour chaque service, et le CD deploiera ce tag.
        stage('Publication dans le registre prive') {
            steps {
                withCredentials([usernamePassword(credentialsId: 'registre',
                                                  usernameVariable: 'REG_USER',
                                                  passwordVariable: 'REG_MDP')]) {
                    // Configuration Docker temporaire propre au build : l'identifiant du
                    // registre n'est jamais ecrit dans le profil de l'utilisateur Jenkins
                    withEnv(["DOCKER_CONFIG=${env.WORKSPACE}/.docker-registre"]) {
                        script {
                            sh 'rm -rf "$DOCKER_CONFIG" && mkdir -m 700 "$DOCKER_CONFIG"'
                            sh 'printf "%s" "$REG_MDP" | docker login "${REGISTRE%%/*}" -u "$REG_USER" --password-stdin'
                            try {
                                sh 'rm -f images-publiees.txt'
                                for (int i = 0; i < SERVICES.size(); i++) {
                                    def name = SERVICES[i][0]
                                    def locale = "${env.DOCKERHUB_USER}/${name}:${env.IMAGE_TAG}"
                                    def cible = "${env.REGISTRE}/${name}:${env.IMAGE_TAG}"
                                    sh "docker tag ${locale} ${cible}"
                                    sh "docker push --quiet ${cible}"
                                    sh "docker image inspect --format '{{index .RepoDigests 0}}' ${cible} >> images-publiees.txt"
                                    // retire seulement l'etiquette du registre (les couches restent
                                    // utilisees par l'image locale, nettoyee par le post)
                                    sh "docker rmi ${cible} > /dev/null"
                                }
                            } finally {
                                sh 'docker logout "${REGISTRE%%/*}" > /dev/null; rm -rf "$DOCKER_CONFIG"'
                            }
                            sh 'echo "Images publiees (tag ${IMAGE_TAG}) :"; cat images-publiees.txt'
                            archiveArtifacts artifacts: 'images-publiees.txt', fingerprint: true
                        }
                    }
                }
            }
        }

        // 8. Enchainement CI -> CD : uniquement pour un build de main, et seulement
        // si tous les stages precedents sont passes (sinon on n'arrive pas ici).
        // Le CD recoit le tag EXACT de ce build : pas de copie a la main, et jamais
        // le tag d'un build de branche. Le CD ne demarre donc jamais avant la fin
        // du CI. wait: false : le CI se termine sans attendre le deploiement (le
        // resultat du CD est visible dans son propre job).
        stage('Declenchement du CD') {
            when {
                expression { env.BRANCHE == 'origin/main' || env.BRANCHE == 'main' }
            }
            steps {
                build job: 'Plateforme-DevSecOps-CD', wait: false,
                      parameters: [string(name: 'IMAGE_TAG', value: env.IMAGE_TAG)]
                echo "CD lance : deploiement en preprod de la version ${env.IMAGE_TAG}"
            }
        }
    }

    // Nettoyage apres chaque build, meme en echec : garde les images des 2 derniers
    // builds, supprime les plus anciennes et les images orphelines, sans toucher aux
    // images de base ni au cache de construction (sinon tout serait retelecharge).
    post {
        always {
            sh '''
                set +e
                garder_depuis=$((BUILD_NUMBER - 1))
                docker images "${DOCKERHUB_USER}/*" --format '{{.Repository}}:{{.Tag}}' | while read -r image; do
                    numero=${image##*:}
                    numero=${numero%%-*}
                    case "$numero" in ''|*[!0-9]*) continue ;; esac
                    if [ "$numero" -lt "$garder_depuis" ]; then
                        docker rmi "$image" > /dev/null && echo "Image supprimee : $image"
                    fi
                done
                docker image prune -f
                echo "Espace utilise par Docker :"
                docker system df
            '''
        }
    }
}
