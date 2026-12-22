{{/*
Etiquettes communes a toutes les ressources : permettent de retrouver ce que
Helm a deploye (kubectl get all -l app.kubernetes.io/instance=<release>).
*/}}
{{- define "onlineboutique.labels" -}}
app.kubernetes.io/part-of: onlineboutique
app.kubernetes.io/instance: {{ .Release.Name }}
app.kubernetes.io/managed-by: {{ .Release.Service }}
helm.sh/chart: {{ .Chart.Name }}-{{ .Chart.Version }}
{{- end -}}

{{/*
Image d'un microservice : <repository>/<service>:<tag>.
Parametre : dict "root" (contexte racine) et "name" (nom du service).
*/}}
{{- define "onlineboutique.image" -}}
{{ .root.Values.image.repository }}/{{ .name }}:{{ .root.Values.image.tag }}
{{- end -}}
