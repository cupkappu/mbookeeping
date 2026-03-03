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
{{- define "mbookeeping.jwtSecret" -}}
{{- if .Values.global.jwtSecret }}
{{- .Values.global.jwtSecret }}
{{- else }}
{{- randAlphaNum 32 }}
{{- end }}
{{- end }}
