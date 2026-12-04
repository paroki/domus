{{/*
Chart name, truncated to DNS label limit.
*/}}
{{- define "domus.name" -}}
{{- default .Chart.Name .Values.nameOverride | trunc 63 | trimSuffix "-" }}
{{- end }}

{{/*
Fully qualified release name used as resource name prefix.
*/}}
{{- define "domus.fullname" -}}
{{- if .Values.fullnameOverride }}
{{- .Values.fullnameOverride | trunc 63 | trimSuffix "-" }}
{{- else }}
{{- $name := default .Chart.Name .Values.nameOverride }}
{{- if contains $name .Release.Name }}
{{- .Release.Name | trunc 63 | trimSuffix "-" }}
{{- else }}
{{- printf "%s-%s" .Release.Name $name | trunc 63 | trimSuffix "-" }}
{{- end }}
{{- end }}
{{- end }}

{{- define "domus.chart" -}}
{{- printf "%s-%s" .Chart.Name .Chart.Version | replace "+" "_" | trunc 63 | trimSuffix "-" }}
{{- end }}

{{/*
Common labels.
*/}}
{{- define "domus.labels" -}}
helm.sh/chart: {{ include "domus.chart" . }}
{{ include "domus.selectorLabels" . }}
app.kubernetes.io/version: {{ .Chart.AppVersion | quote }}
app.kubernetes.io/managed-by: {{ .Release.Service }}
app.kubernetes.io/part-of: domus
{{- end }}

{{/*
Selector labels.
*/}}
{{- define "domus.selectorLabels" -}}
app.kubernetes.io/name: {{ include "domus.name" . }}
app.kubernetes.io/instance: {{ .Release.Name }}
{{- end }}

{{- define "domus.serviceAccountName" -}}
{{- if .Values.serviceAccount.create }}
{{- default (include "domus.fullname" .) .Values.serviceAccount.name }}
{{- else }}
{{- default "default" .Values.serviceAccount.name }}
{{- end }}
{{- end }}

{{/*
Container image reference.
*/}}
{{- define "domus.image" -}}
{{- $tag := default .Chart.AppVersion .Values.image.tag }}
{{- if .Values.global.imageRegistry }}
{{- printf "%s/%s:%s" .Values.global.imageRegistry .Values.image.repository $tag }}
{{- else }}
{{- printf "%s:%s" .Values.image.repository $tag }}
{{- end }}{{- with .Values.image.digest }}@{{ . }}{{- end }}
{{- end }}

{{/*
Environment variables from values.config.
*/}}
{{- define "domus.env" -}}
{{- $c := .Values.config -}}
- name: APP_PORT
  value: {{ .Values.port | quote }}
- name: APP_LOG_LEVEL
  value: {{ $c.logLevel | quote }}
{{- with $c.logFile }}
- name: APP_LOG_FILE
  value: {{ . | quote }}
{{- end }}
- name: APP_AUTO_MIGRATE
  value: {{ $c.autoMigrate | quote }}
{{- with $c.corsOrigins }}
- name: APP_CORS_ORIGINS
  value: {{ . | quote }}
{{- end }}
{{- with $c.publicUrl }}
- name: APP_PUBLIC_URL
  value: {{ . | quote }}
{{- end }}
{{- with .Values.config.user }}
{{- with .superAdminEmail }}
- name: USER_SUPER_ADMIN_EMAIL
  value: {{ . | quote }}
{{- end }}
{{- with .superAdminName }}
- name: USER_SUPER_ADMIN_NAME
  value: {{ . | quote }}
{{- end }}
{{- end }}
{{- with .Values.existingSecret }}
{{- range $env, $key := dict "APP_SECRET" "app-secret" "APP_DB_URL" "db-url" "AUTH_GOOGLE_ID" "google-id" "AUTH_GOOGLE_SECRET" "google-secret" "AUTH_GITHUB_ID" "github-id" "AUTH_GITHUB_SECRET" "github-secret" "APP_SMTP_PASS" "smtp-pass" "APP_GOWA_BASIC_USER" "gowa-basic-user" "APP_GOWA_BASIC_PASS" "gowa-basic-pass" "APP_GOWA_WEBHOOK_SECRET" "gowa-webhook-secret" "APP_S3_ACCESS_KEY_ID" "s3-access-key-id" "APP_S3_SECRET_ACCESS_KEY" "s3-secret-access-key" }}
- name: {{ $env }}
  valueFrom:
    secretKeyRef:
      name: {{ $.Values.existingSecret }}
      key: {{ $key }}
      optional: true
{{- end }}
{{- end }}
{{- with $c.smtp }}
{{- with .host }}
- name: APP_SMTP_HOST
  value: {{ . | quote }}
{{- end }}
- name: APP_SMTP_PORT
  value: {{ .port | quote }}
{{- with .user }}
- name: APP_SMTP_USER
  value: {{ . | quote }}
{{- end }}
{{- with .from }}
- name: APP_SMTP_FROM
  value: {{ . | quote }}
{{- end }}
{{- end }}
{{- with $c.gowa }}
{{- with .baseUrl }}
- name: APP_GOWA_BASE_URL
  value: {{ . | quote }}
{{- end }}
{{- with .deviceId }}
- name: APP_GOWA_DEVICE_ID
  value: {{ . | quote }}
{{- end }}
{{- end }}
{{- with $c.s3 }}
{{- with .endpoint }}
- name: APP_S3_ENDPOINT
  value: {{ . | quote }}
{{- end }}
{{- with .bucket }}
- name: APP_S3_BUCKET
  value: {{ . | quote }}
{{- end }}
{{- with .region }}
- name: APP_S3_REGION
  value: {{ . | quote }}
{{- end }}
{{- end }}
{{- with $c.sentry }}
{{- with .dsn }}
- name: APP_SENTRY_DSN
  value: {{ . | quote }}
{{- end }}
- name: APP_SENTRY_ENVIRONMENT
  value: {{ .environment | quote }}
- name: APP_SENTRY_RELEASE
  value: {{ default $.Chart.AppVersion .release | quote }}
{{- end }}
{{- with .Values.extraEnv }}
{{ toYaml . }}
{{- end }}
{{- end }}
