{{/*
Expand the name of the chart.
*/}}
{{- define "mbookeeping.name" -}}
{{- default .Chart.Name .Values.nameOverride | trunc 63 | trimSuffix "-" }}
{{- end }}

{{/*
Create a default fully qualified app name.
*/}}
{{- define "mbookeeping.fullname" -}}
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
{{- define "mbookeeping.chart" -}}
{{- printf "%s-%s" .Chart.Name .Chart.Version | replace "+" "_" | trunc 63 | trimSuffix "-" }}
{{- end }}

{{/*
Common labels
*/}}
{{- define "mbookeeping.labels" -}}
helm.sh/chart: {{ include "mbookeeping.chart" . }}
{{ include "mbookeeping.selectorLabels" . }}
{{- if .Chart.AppVersion }}
app.kubernetes.io/version: {{ .Chart.AppVersion | quote }}
{{- end }}
app.kubernetes.io/managed-by: {{ .Release.Service }}
{{- end }}

{{/*
Selector labels
*/}}
{{- define "mbookeeping.selectorLabels" -}}
app.kubernetes.io/name: {{ include "mbookeeping.name" . }}
app.kubernetes.io/instance: {{ .Release.Name }}
{{- end }}

{{/*
Create the name of the service account to use
*/}}
{{- define "mbookeeping.serviceAccountName" -}}
{{- if .Values.serviceAccount.create }}
{{- default (include "mbookeeping.fullname" .) .Values.serviceAccount.name }}
{{- else }}
{{- default "default" .Values.serviceAccount.name }}
{{- end }}
{{- end }}

{{/*
Frontend labels
*/}}
{{- define "mbookeeping.frontend.labels" -}}
helm.sh/chart: {{ include "mbookeeping.chart" . }}
{{ include "mbookeeping.frontend.selectorLabels" . }}
app.kubernetes.io/managed-by: {{ .Release.Service }}
{{- end }}

{{- define "mbookeeping.frontend.selectorLabels" -}}
app.kubernetes.io/name: {{ include "mbookeeping.name" . }}-frontend
app.kubernetes.io/instance: {{ .Release.Name }}
{{- end }}

{{/*
Rate Service labels
*/}}
{{- define "mbookeeping.rateService.labels" -}}
helm.sh/chart: {{ include "mbookeeping.chart" . }}
{{ include "mbookeeping.rateService.selectorLabels" . }}
app.kubernetes.io/managed-by: {{ .Release.Service }}
{{- end }}

{{- define "mbookeeping.rateService.selectorLabels" -}}
app.kubernetes.io/name: {{ include "mbookeeping.name" . }}-rate-service
app.kubernetes.io/instance: {{ .Release.Name }}
{{- end }}

{{/*
Journal Service labels
*/}}
{{- define "mbookeeping.journalService.labels" -}}
helm.sh/chart: {{ include "mbookeeping.chart" . }}
{{ include "mbookeeping.journalService.selectorLabels" . }}
app.kubernetes.io/managed-by: {{ .Release.Service }}
{{- end }}

{{- define "mbookeeping.journalService.selectorLabels" -}}
app.kubernetes.io/name: {{ include "mbookeeping.name" . }}-journal-service
app.kubernetes.io/instance: {{ .Release.Name }}
{{- end }}

{{/*
Identity Service labels
*/}}
{{- define "mbookeeping.identityService.labels" -}}
helm.sh/chart: {{ include "mbookeeping.chart" . }}
{{ include "mbookeeping.identityService.selectorLabels" . }}
app.kubernetes.io/managed-by: {{ .Release.Service }}
{{- end }}

{{- define "mbookeeping.identityService.selectorLabels" -}}
app.kubernetes.io/name: {{ include "mbookeeping.name" . }}-identity-service
app.kubernetes.io/instance: {{ .Release.Name }}
{{- end }}

{{/*
Transaction Service labels
*/}}
{{- define "mbookeeping.transactionService.labels" -}}
helm.sh/chart: {{ include "mbookeeping.chart" . }}
{{ include "mbookeeping.transactionService.selectorLabels" . }}
app.kubernetes.io/managed-by: {{ .Release.Service }}
{{- end }}

{{- define "mbookeeping.transactionService.selectorLabels" -}}
app.kubernetes.io/name: {{ include "mbookeeping.name" . }}-transaction-service
app.kubernetes.io/instance: {{ .Release.Name }}
{{- end }}

{{/*
Social Service labels
*/}}
{{- define "mbookeeping.socialService.labels" -}}
helm.sh/chart: {{ include "mbookeeping.chart" . }}
{{ include "mbookeeping.socialService.selectorLabels" . }}
app.kubernetes.io/managed-by: {{ .Release.Service }}
{{- end }}

{{- define "mbookeeping.socialService.selectorLabels" -}}
app.kubernetes.io/name: {{ include "mbookeeping.name" . }}-social-service
app.kubernetes.io/instance: {{ .Release.Name }}
{{- end }}

{{/*
Category Service labels
*/}}
{{- define "mbookeeping.categoryService.labels" -}}
helm.sh/chart: {{ include "mbookeeping.chart" . }}
{{ include "mbookeeping.categoryService.selectorLabels" . }}
app.kubernetes.io/managed-by: {{ .Release.Service }}
{{- end }}

{{- define "mbookeeping.categoryService.selectorLabels" -}}
app.kubernetes.io/name: {{ include "mbookeeping.name" . }}-category-service
app.kubernetes.io/instance: {{ .Release.Name }}
{{- end }}

{{/*
Report Service labels
*/}}
{{- define "mbookeeping.reportService.labels" -}}
helm.sh/chart: {{ include "mbookeeping.chart" . }}
{{ include "mbookeeping.reportService.selectorLabels" . }}
app.kubernetes.io/managed-by: {{ .Release.Service }}
{{- end }}

{{- define "mbookeeping.reportService.selectorLabels" -}}
app.kubernetes.io/name: {{ include "mbookeeping.name" . }}-report-service
app.kubernetes.io/instance: {{ .Release.Name }}
{{- end }}

{{/*
Admin Service labels
*/}}
{{- define "mbookeeping.adminService.labels" -}}
helm.sh/chart: {{ include "mbookeeping.chart" . }}
{{ include "mbookeeping.adminService.selectorLabels" . }}
app.kubernetes.io/managed-by: {{ .Release.Service }}
{{- end }}

{{- define "mbookeeping.adminService.selectorLabels" -}}
app.kubernetes.io/name: {{ include "mbookeeping.name" . }}-admin-service
app.kubernetes.io/instance: {{ .Release.Name }}
{{- end }}

{{/*
JWT Secret helper
*/}}
{{- define "mbookeeping.jwtSecretName" -}}
{{- printf "%s-jwt" (include "mbookeeping.fullname" .) -}}
{{- end }}

{{- define "mbookeeping.jwtSecretValue" -}}
{{- if hasKey .Values.global "_resolvedJwtSecret" -}}
{{- index .Values.global "_resolvedJwtSecret" -}}
{{- else -}}
{{- $secretName := include "mbookeeping.jwtSecretName" . -}}
{{- $existing := lookup "v1" "Secret" .Release.Namespace $secretName -}}
{{- $secretValue := "" -}}
{{- if and $existing (hasKey $existing.data "secret") -}}
{{- $secretValue = (index $existing.data "secret" | b64dec) -}}
{{- else if .Values.global.jwtSecret -}}
{{- $secretValue = .Values.global.jwtSecret -}}
{{- else -}}
{{- $secretValue = randAlphaNum 48 -}}
{{- end -}}
{{- $_ := set .Values.global "_resolvedJwtSecret" $secretValue -}}
{{- $secretValue -}}
{{- end -}}
{{- end }}

{{- define "mbookeeping.jwtSecretChecksum" -}}
{{- $secretName := include "mbookeeping.jwtSecretName" . -}}
{{- $existing := lookup "v1" "Secret" .Release.Namespace $secretName -}}
{{- if .Values.global.jwtSecret -}}
{{- sha256sum .Values.global.jwtSecret -}}
{{- else if and $existing (hasKey $existing.data "secret") -}}
{{- sha256sum (index $existing.data "secret") -}}
{{- else -}}
{{- sha256sum $secretName -}}
{{- end -}}
{{- end }}

{{/*
Resolve image references with optional global registry prefix.
*/}}
{{- define "mbookeeping.image" -}}
{{- $registry := trimSuffix "/" (default "" .registry) -}}
{{- if $registry -}}
{{- printf "%s/%s:%s" $registry .repository .tag -}}
{{- else -}}
{{- printf "%s:%s" .repository .tag -}}
{{- end -}}
{{- end }}

{{/*
Common imagePullSecrets block for workloads.
*/}}
{{- define "mbookeeping.imagePullSecrets" -}}
{{- if .Values.global.imagePullSecrets }}
imagePullSecrets:
{{- range .Values.global.imagePullSecrets }}
  - name: {{ . | quote }}
{{- end }}
{{- end }}
{{- end }}

{{/*
Common container security defaults
*/}}
{{- define "mbookeeping.containerSecurityContext" -}}
{{- if .Values.global.containerSecurityContext -}}
{{ toYaml .Values.global.containerSecurityContext }}
{{- else -}}
allowPrivilegeEscalation: false
capabilities:
  drop:
    - ALL
{{- end }}
{{- end }}

{{/*
Common pod security defaults
*/}}
{{- define "mbookeeping.podSecurityContext" -}}
{{- if .Values.global.podSecurityContext -}}
{{ toYaml .Values.global.podSecurityContext }}
{{- else -}}
seccompProfile:
  type: RuntimeDefault
{{- end -}}
{{- end }}

{{/*
Reject placeholder credentials in production-like installs.
*/}}
{{- define "mbookeeping.validateValues" -}}
{{- $errors := list -}}
{{- if eq (default "development" .Values.global.environment) "production" -}}
  {{- if and .Values.postgresql.enabled (or (not .Values.postgresql.auth.password) (contains "change-me" .Values.postgresql.auth.password)) -}}
    {{- $errors = append $errors "postgresql.auth.password must be set to a non-placeholder value when global.environment=production" -}}
  {{- end -}}
  {{- if and .Values.redis.enabled .Values.redis.auth.enabled (or (not .Values.redis.auth.password) (contains "change-me" .Values.redis.auth.password)) -}}
    {{- $errors = append $errors "redis.auth.password must be set to a non-placeholder value when global.environment=production" -}}
  {{- end -}}
  {{- if and .Values.clickhouse.enabled (or (not .Values.clickhouse.auth.password) (contains "change-me" .Values.clickhouse.auth.password)) -}}
    {{- $errors = append $errors "clickhouse.auth.password must be set to a non-placeholder value when global.environment=production" -}}
  {{- end -}}
  {{- range .Values.ingress.hosts }}
    {{- if contains "example.com" .host -}}
      {{- $errors = append $errors "ingress.hosts[*].host must be replaced with a real hostname when global.environment=production" -}}
    {{- end -}}
  {{- end -}}
{{- end -}}
{{- if gt (len $errors) 0 -}}
{{- fail (printf "invalid mbookeeping chart values:\n- %s" (join "\n- " $errors)) -}}
{{- end -}}
{{- end }}

{{/*
Dependency service helpers
*/}}
{{- define "mbookeeping.postgresql.host" -}}
{{- $root := .root -}}
{{- if $root.Values.postgresql.enabled -}}
{{- printf "%s-postgresql" $root.Release.Name -}}
{{- else -}}
{{- .host -}}
{{- end -}}
{{- end }}

{{- define "mbookeeping.postgresql.port" -}}
{{- $root := .root -}}
{{- if $root.Values.postgresql.enabled -}}
{{- printf "%v" $root.Values.postgresql.service.ports.postgresql -}}
{{- else -}}
{{- printf "%v" .port -}}
{{- end -}}
{{- end }}

{{- define "mbookeeping.postgresql.user" -}}
{{- $root := .root -}}
{{- if $root.Values.postgresql.enabled -}}
{{- $root.Values.postgresql.auth.username -}}
{{- else -}}
{{- .user -}}
{{- end -}}
{{- end }}

{{- define "mbookeeping.postgresql.password" -}}
{{- $root := .root -}}
{{- if $root.Values.postgresql.enabled -}}
{{- $root.Values.postgresql.auth.password -}}
{{- else -}}
{{- .password -}}
{{- end -}}
{{- end }}

{{- define "mbookeeping.postgresql.database" -}}
{{- $root := .root -}}
{{- if $root.Values.postgresql.enabled -}}
{{- $root.Values.postgresql.auth.database -}}
{{- else -}}
{{- .database -}}
{{- end -}}
{{- end }}

{{- define "mbookeeping.redis.addr" -}}
{{- $root := .root -}}
{{- if $root.Values.redis.enabled -}}
{{- printf "%s-redis-master:%v" $root.Release.Name $root.Values.redis.service.ports.redis -}}
{{- else -}}
{{- .addr -}}
{{- end -}}
{{- end }}

{{- define "mbookeeping.redis.password" -}}
{{- $root := .root -}}
{{- if and $root.Values.redis.enabled $root.Values.redis.auth.enabled -}}
{{- $root.Values.redis.auth.password -}}
{{- else -}}
{{- .password -}}
{{- end -}}
{{- end }}

{{- define "mbookeeping.clickhouse.host" -}}
{{- $root := .root -}}
{{- if $root.Values.clickhouse.enabled -}}
{{- printf "%s-clickhouse" $root.Release.Name -}}
{{- else -}}
{{- .host -}}
{{- end -}}
{{- end }}

{{- define "mbookeeping.clickhouse.tcpPort" -}}
{{- $root := .root -}}
{{- if $root.Values.clickhouse.enabled -}}
{{- printf "%v" $root.Values.clickhouse.service.ports.tcp -}}
{{- else -}}
{{- printf "%v" .port -}}
{{- end -}}
{{- end }}

{{- define "mbookeeping.clickhouse.user" -}}
{{- $root := .root -}}
{{- if $root.Values.clickhouse.enabled -}}
{{- $root.Values.clickhouse.auth.username -}}
{{- else -}}
{{- .user -}}
{{- end -}}
{{- end }}

{{- define "mbookeeping.clickhouse.password" -}}
{{- $root := .root -}}
{{- if $root.Values.clickhouse.enabled -}}
{{- $root.Values.clickhouse.auth.password -}}
{{- else -}}
{{- .password -}}
{{- end -}}
{{- end }}

{{/*
Internal service names and endpoints
*/}}
{{- define "mbookeeping.frontend.serviceName" -}}{{ include "mbookeeping.fullname" . }}-frontend{{- end }}
{{- define "mbookeeping.rateService.serviceName" -}}{{ include "mbookeeping.fullname" . }}-rate-service{{- end }}
{{- define "mbookeeping.journalService.serviceName" -}}{{ include "mbookeeping.fullname" . }}-journal-service{{- end }}
{{- define "mbookeeping.identityService.serviceName" -}}{{ include "mbookeeping.fullname" . }}-identity-service{{- end }}
{{- define "mbookeeping.transactionService.serviceName" -}}{{ include "mbookeeping.fullname" . }}-transaction-service{{- end }}
{{- define "mbookeeping.socialService.serviceName" -}}{{ include "mbookeeping.fullname" . }}-social-service{{- end }}
{{- define "mbookeeping.categoryService.serviceName" -}}{{ include "mbookeeping.fullname" . }}-category-service{{- end }}
{{- define "mbookeeping.reportService.serviceName" -}}{{ include "mbookeeping.fullname" . }}-report-service{{- end }}
{{- define "mbookeeping.adminService.serviceName" -}}{{ include "mbookeeping.fullname" . }}-admin-service{{- end }}

{{- define "mbookeeping.identityService.restURL" -}}http://{{ include "mbookeeping.identityService.serviceName" . }}:{{ .Values.identityService.service.restPort }}{{- end }}
{{- define "mbookeeping.rateService.restURL" -}}http://{{ include "mbookeeping.rateService.serviceName" . }}:{{ .Values.rateService.service.restPort }}{{- end }}
{{- define "mbookeeping.rateService.grpcAddr" -}}{{ include "mbookeeping.rateService.serviceName" . }}:{{ .Values.rateService.service.grpcPort }}{{- end }}
{{- define "mbookeeping.journalService.graphqlURL" -}}http://{{ include "mbookeeping.journalService.serviceName" . }}:{{ .Values.journalService.service.graphqlPort }}{{- end }}
{{- define "mbookeeping.journalService.grpcAddr" -}}{{ include "mbookeeping.journalService.serviceName" . }}:{{ .Values.journalService.service.grpcPort }}{{- end }}
{{- define "mbookeeping.transactionService.restURL" -}}http://{{ include "mbookeeping.transactionService.serviceName" . }}:{{ .Values.transactionService.service.restPort }}{{- end }}
{{- define "mbookeeping.transactionService.grpcAddr" -}}{{ include "mbookeeping.transactionService.serviceName" . }}:{{ .Values.transactionService.service.grpcPort }}{{- end }}
{{- define "mbookeeping.categoryService.restURL" -}}http://{{ include "mbookeeping.categoryService.serviceName" . }}:{{ .Values.categoryService.service.port }}{{- end }}
{{- define "mbookeeping.reportService.restURL" -}}http://{{ include "mbookeeping.reportService.serviceName" . }}:{{ .Values.reportService.service.port }}{{- end }}
{{- define "mbookeeping.adminService.restURL" -}}http://{{ include "mbookeeping.adminService.serviceName" . }}:{{ .Values.adminService.service.restPort }}{{- end }}
