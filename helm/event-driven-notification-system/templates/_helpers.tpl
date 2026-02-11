{{/*
Expand the name of the chart.
*/}}
{{- define "notification-system.name" -}}
{{- default .Chart.Name .Values.nameOverride | trunc 63 | trimSuffix "-" }}
{{- end }}

{{/*
Create a default fully qualified app name.
*/}}
{{- define "notification-system.fullname" -}}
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

{{/*
Create chart name and version as used by the chart label.
*/}}
{{- define "notification-system.chart" -}}
{{- printf "%s-%s" .Chart.Name .Chart.Version | replace "+" "_" | trunc 63 | trimSuffix "-" }}
{{- end }}

{{/*
Common labels
*/}}
{{- define "notification-system.labels" -}}
helm.sh/chart: {{ include "notification-system.chart" . }}
{{ include "notification-system.selectorLabels" . }}
{{- if .Chart.AppVersion }}
app.kubernetes.io/version: {{ .Chart.AppVersion | quote }}
{{- end }}
app.kubernetes.io/managed-by: {{ .Release.Service }}
{{- end }}

{{/*
Selector labels
*/}}
{{- define "notification-system.selectorLabels" -}}
app.kubernetes.io/name: {{ include "notification-system.name" . }}
app.kubernetes.io/instance: {{ .Release.Name }}
{{- end }}

{{/*
Create the name of the service account to use
*/}}
{{- define "notification-system.serviceAccountName" -}}
{{- if .Values.serviceAccount.create }}
{{- default (include "notification-system.fullname" .) .Values.serviceAccount.name }}
{{- else }}
{{- default "default" .Values.serviceAccount.name }}
{{- end }}
{{- end }}

{{/*
PostgreSQL host
*/}}
{{- define "notification-system.postgresql.host" -}}
{{- if .Values.postgresql.enabled }}
{{- printf "%s-postgresql" (include "notification-system.fullname" .) }}
{{- else }}
{{- .Values.postgresql.external.host }}
{{- end }}
{{- end }}

{{/*
PostgreSQL port
*/}}
{{- define "notification-system.postgresql.port" -}}
{{- if .Values.postgresql.enabled }}
{{- print "5432" }}
{{- else }}
{{- .Values.postgresql.external.port }}
{{- end }}
{{- end }}

{{/*
PostgreSQL username
*/}}
{{- define "notification-system.postgresql.username" -}}
{{- if .Values.postgresql.enabled }}
{{- .Values.postgresql.auth.username }}
{{- else }}
{{- .Values.postgresql.external.username }}
{{- end }}
{{- end }}

{{/*
PostgreSQL password
*/}}
{{- define "notification-system.postgresql.password" -}}
{{- if .Values.postgresql.enabled }}
{{- .Values.postgresql.auth.password }}
{{- else }}
{{- .Values.postgresql.external.password }}
{{- end }}
{{- end }}

{{/*
PostgreSQL database
*/}}
{{- define "notification-system.postgresql.database" -}}
{{- if .Values.postgresql.enabled }}
{{- .Values.postgresql.auth.database }}
{{- else }}
{{- .Values.postgresql.external.database }}
{{- end }}
{{- end }}

{{/*
Redis host
*/}}
{{- define "notification-system.redis.host" -}}
{{- if .Values.redis.enabled }}
{{- printf "%s-redis" (include "notification-system.fullname" .) }}
{{- else }}
{{- .Values.redis.external.host }}
{{- end }}
{{- end }}

{{/*
Redis port
*/}}
{{- define "notification-system.redis.port" -}}
{{- if .Values.redis.enabled }}
{{- print "6379" }}
{{- else }}
{{- .Values.redis.external.port }}
{{- end }}
{{- end }}

{{/*
Redis password
*/}}
{{- define "notification-system.redis.password" -}}
{{- if .Values.redis.enabled }}
{{- .Values.redis.auth.password }}
{{- else }}
{{- .Values.redis.external.password }}
{{- end }}
{{- end }}

{{/*
RabbitMQ host
*/}}
{{- define "notification-system.rabbitmq.host" -}}
{{- if .Values.rabbitmq.enabled }}
{{- printf "%s-rabbitmq" (include "notification-system.fullname" .) }}
{{- else }}
{{- .Values.rabbitmq.external.host }}
{{- end }}
{{- end }}

{{/*
RabbitMQ port
*/}}
{{- define "notification-system.rabbitmq.port" -}}
{{- if .Values.rabbitmq.enabled }}
{{- print "5672" }}
{{- else }}
{{- .Values.rabbitmq.external.port }}
{{- end }}
{{- end }}

{{/*
RabbitMQ username
*/}}
{{- define "notification-system.rabbitmq.username" -}}
{{- if .Values.rabbitmq.enabled }}
{{- .Values.rabbitmq.auth.username }}
{{- else }}
{{- .Values.rabbitmq.external.username }}
{{- end }}
{{- end }}

{{/*
RabbitMQ password
*/}}
{{- define "notification-system.rabbitmq.password" -}}
{{- if .Values.rabbitmq.enabled }}
{{- .Values.rabbitmq.auth.password }}
{{- else }}
{{- .Values.rabbitmq.external.password }}
{{- end }}
{{- end }}
