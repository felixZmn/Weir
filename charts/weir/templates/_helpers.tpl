{{- define "weir.name" -}}
weir
{{- end -}}

{{- define "weir.fullname" -}}
{{ include "weir.name" . }}
{{- end -}}

{{- define "weir.dbSecretName" -}}
{{- if .Values.database.secretName -}}
{{ .Values.database.secretName }}
{{- else -}}
{{ .Values.database.name }}-pguser-{{ .Values.database.user }}
{{- end -}}
{{- end -}}

{{/*
Image reference: digest if set, else explicit tag, else the chart appVersion.
Call with: dict "root" . "repository" <repo> "tag" <tag> "digest" <digest>
*/}}
{{- define "weir.image" -}}
{{- if .digest -}}
{{ .repository }}@{{ .digest }}
{{- else if .tag -}}
{{ .repository }}:{{ .tag }}
{{- else -}}
{{ .repository }}:{{ .root.Chart.AppVersion }}
{{- end -}}
{{- end -}}
