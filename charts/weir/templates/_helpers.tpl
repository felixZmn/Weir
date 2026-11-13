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
