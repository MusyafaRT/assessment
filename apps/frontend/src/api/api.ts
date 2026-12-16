/* eslint-disable */
/* tslint:disable */
// @ts-nocheck
/*
 * ---------------------------------------------------------------
 * ## THIS FILE WAS GENERATED VIA SWAGGER-TYPESCRIPT-API        ##
 * ##                                                           ##
 * ## AUTHOR: acacode                                           ##
 * ## SOURCE: https://github.com/acacode/swagger-typescript-api ##
 * ---------------------------------------------------------------
 */

export enum ModelRagSourceType {
  RagSourceText = "text",
  RagSourceMarkdown = "markdown",
  RagSourcePDF = "pdf",
}

export enum ModelRagDocumentStatus {
  RagStatusPending = "pending",
  RagStatusProcessing = "processing",
  RagStatusReady = "ready",
  RagStatusFailed = "failed",
}

export interface HandlerAddCourseUserRequest {
  user_id: string;
}

export interface HandlerBatchUploadRagItemError {
  error?: string;
  file_name?: string;
}

export interface HandlerBatchUploadRagResponse {
  documents?: ModelRagDocument[];
  failed?: HandlerBatchUploadRagItemError[];
  succeeded?: number;
  total?: number;
}

export interface HandlerCreateAssessmentRequest {
  /** @example "uuid" */
  course_id?: string;
  description?: string;
  instructions?: string;
  /** @example 2 */
  max_attempts?: number;
  /** @example 70 */
  passing_score?: number;
  /** @example 60 */
  time_limit_minutes?: number;
  /** @example "Ujian Tengah Semester" */
  title: string;
}

export interface HandlerCreateChoiceRequest {
  /** @example "Jakarta" */
  content: string;
  /** @example true */
  is_correct?: boolean;
  position?: number;
}

export interface HandlerCreateCourseRequest {
  /** @example "Kumpulan ujian matematika" */
  description?: string;
  /** @example "Matematika Dasar" */
  title: string;
}

export interface HandlerCreateQuestionRequest {
  explanation_answer?: string;
  model_answer?: string;
  /** @example 2 */
  points?: number;
  position?: number;
  /** @example "Ibukota Indonesia?" */
  text: string;
  /** @example "single_choice" */
  type: string;
}

export interface HandlerCreateRagDocumentRequest {
  /** @example "Matriks adalah susunan bilangan..." */
  content: string;
  /** @example "550e8400-e29b-41d4-a716-446655440000" */
  course_id?: string;
  /** @example "modul-1.md" */
  file_name?: string;
  metadata?: Record<string, any>;
  /** @example "text/markdown" */
  mime_type?: string;
  /** @example "markdown" */
  source_type?: ModelRagSourceType;
  /** @example "Modul 1: Aljabar Linear" */
  title: string;
}

export interface HandlerCreateSectionRequest {
  description?: string;
  points_per_question?: number;
  /** @example 1 */
  position?: number;
  target_questions?: number;
  time_limit_minutes?: number;
  /** @example "Bagian A" */
  title: string;
  topic?: string;
  weight?: number;
}

export interface HandlerGenerateAssessmentRequest {
  assessment_id?: string;
  /** @example "550e8400-e29b-41d4-a716-446655440000" */
  course_id?: string;
  /** @example "Kuis otomatis dari Modul 1" */
  description?: string;
  /** @example "medium" */
  difficulty?: string;
  document_ids?: string[];
  instructions?: string;
  /** @example "id" */
  language?: string;
  /** @example 5 */
  num_questions?: number;
  /** @example 1 */
  points?: number;
  /** @example ["single_choice","multiple_choice"] */
  question_types?: string[];
  /** @example "matriks identitas dan determinan" */
  rag_query?: string;
  section_id?: string;
  /** @example "Bagian A" */
  section_title?: string;
  /** @example "Matriks adalah susunan bilangan berbentuk persegi panjang..." */
  source_text?: string;
  /** @example 30 */
  time_limit_minutes?: number;
  /** @example "Kuis Aljabar Linear" */
  title?: string;
  /** @example "Operasi matriks dan determinan" */
  topic?: string;
}

export interface HandlerGenerateAssessmentResponse {
  assessment?: ModelAssessment;
  model?: string;
  questions?: HandlerGeneratedQuestionResponse[];
  section?: ModelSection;
}

export interface HandlerGeneratedQuestionResponse {
  choices?: ModelQuestionChoice[];
  question?: ModelQuestion;
}

export interface HandlerGradeAnswerRequest {
  /** @example "Kurang penjelasan tentang klorofil" */
  feedback?: string;
  /** @example 6 */
  points: number;
}

export interface HandlerLoginRequest {
  /** @example "user@example.com" */
  email: string;
  /** @example "secret123" */
  password: string;
}

export interface HandlerLoginResponse {
  token?: string;
  user?: ModelUser;
}

export interface HandlerRegisterRequest {
  /** @example "user@example.com" */
  email: string;
  /** @example "John Doe" */
  full_name: string;
  /**
   * @minLength 8
   * @example "secret123"
   */
  password: string;
}

export interface HandlerSaveAnswerRequest {
  /**
   * untuk isian/esai
   * @example "fotosintesis adalah..."
   */
  answer_text?: string;
  /** untuk pilihan ganda */
  choice_ids?: string[];
  /** @example "uuid" */
  question_id: string;
}

export interface HandlerSearchRagRequest {
  course_id?: string;
  document_ids?: string[];
  /** @example 0.3 */
  min_similarity?: number;
  /** @example "Apa itu matriks identitas?" */
  query: string;
  /** @example 5 */
  top_k?: number;
}

export interface HandlerSearchRagResponse {
  count?: number;
  results?: ModelRagSearchResult[];
}

export interface HandlerUpdateAssessmentRequest {
  course_id?: string;
  description?: string;
  instructions?: string;
  max_attempts?: number;
  passing_score?: number;
  time_limit_minutes?: number;
  /** @minLength 1 */
  title?: string;
}

export interface HandlerUpdateChoiceRequest {
  /** @minLength 1 */
  content?: string;
  is_correct?: boolean;
  position?: number;
}

export interface HandlerUpdateCourseRequest {
  description?: string;
  /** @minLength 1 */
  title?: string;
}

export interface HandlerUpdateQuestionRequest {
  explanation_answer?: string;
  model_answer?: string;
  points?: number;
  position?: number;
  /** @minLength 1 */
  text?: string;
  type?: string;
}

export interface HandlerUpdateSectionRequest {
  description?: string;
  points_per_question?: number;
  position?: number;
  target_questions?: number;
  time_limit_minutes?: number;
  /** @minLength 1 */
  title?: string;
  topic?: string;
  weight?: number;
}

export interface ModelAnswerView {
  answer_text?: string;
  /** kosong = [] supaya JSON stabil */
  choice_ids?: string[];
  /** hanya saat reveal */
  feedback?: string;
  /** id attempt_answers, dipakai endpoint grade */
  id?: string;
  /** hanya saat reveal */
  is_correct?: boolean;
  /** hanya saat reveal */
  points_earned?: number;
  /** hanya saat reveal */
  points_possible?: number;
}

export interface ModelAssessment {
  course_id?: string;
  created_at?: string;
  created_by?: string;
  description?: string;
  id?: string;
  instructions?: string;
  lineage_id?: string;
  max_attempts?: number;
  /** persen 0-100 */
  passing_score?: number;
  published_at?: string;
  status?: string;
  time_limit_minutes?: number;
  title?: string;
  total_question?: number;
  total_sections?: number;
  updated_at?: string;
  version?: number;
}

export interface ModelAttempt {
  assessment_id?: string;
  attempt_number?: number;
  created_at?: string;
  deadline_at?: string;
  expired_at?: string;
  graded_at?: string;
  graded_by?: string;
  id?: string;
  max_score?: number;
  passed?: boolean;
  started_at?: string;
  status?: string;
  submitted_at?: string;
  total_score?: number;
  updated_at?: string;
  user_id?: string;
}

export interface ModelAttemptListItem {
  assessment_id?: string;
  assessment_title?: string;
  attempt_number?: number;
  created_at?: string;
  deadline_at?: string;
  expired_at?: string;
  graded_at?: string;
  graded_by?: string;
  id?: string;
  max_score?: number;
  passed?: boolean;
  started_at?: string;
  status?: string;
  submitted_at?: string;
  total_score?: number;
  updated_at?: string;
  user_id?: string;
}

export interface ModelAttemptSectionView {
  id?: string;
  position?: number;
  questions?: ModelQuestionView[];
  title?: string;
}

export interface ModelAttemptView {
  assessment_id?: string;
  assessment_title?: string;
  attempt_number?: number;
  created_at?: string;
  deadline_at?: string;
  expired_at?: string;
  graded_at?: string;
  graded_by?: string;
  id?: string;
  max_score?: number;
  passed?: boolean;
  sections?: ModelAttemptSectionView[];
  started_at?: string;
  status?: string;
  submitted_at?: string;
  total_score?: number;
  updated_at?: string;
  user_id?: string;
}

export interface ModelChoiceView {
  content?: string;
  id?: string;
  /** hanya saat reveal */
  is_correct?: boolean;
  position?: number;
}

export interface ModelCourse {
  created_at?: string;
  created_by?: string;
  description?: string;
  id?: string;
  title?: string;
  updated_at?: string;
}

export interface ModelCourseUser {
  course_id?: string;
  created_at?: string;
  user_id?: string;
}

export interface ModelQuestion {
  created_at?: string;
  explanation_answer?: string;
  id?: string;
  model_answer?: string;
  points?: number;
  position?: number;
  section_id?: string;
  text?: string;
  type?: string;
  updated_at?: string;
}

export interface ModelQuestionChoice {
  content?: string;
  created_at?: string;
  id?: string;
  is_correct?: boolean;
  position?: number;
  question_id?: string;
}

export interface ModelQuestionView {
  answer?: ModelAnswerView;
  choices?: ModelChoiceView[];
  /** hanya saat reveal */
  explanation_answer?: string;
  id?: string;
  /** hanya saat reveal */
  model_answer?: string;
  points?: number;
  position?: number;
  text?: string;
  type?: string;
}

export interface ModelRagDocument {
  chunk_count?: number;
  content_hash?: string;
  course_id?: string;
  created_at?: string;
  created_by?: string;
  embedding_dim?: number;
  embedding_model?: string;
  error_message?: string;
  file_name?: string;
  id?: string;
  metadata?: Record<string, any>;
  mime_type?: string;
  source_type?: ModelRagSourceType;
  status?: ModelRagDocumentStatus;
  title?: string;
  updated_at?: string;
}

export interface ModelRagSearchResult {
  chunk_id?: string;
  chunk_index?: number;
  content?: string;
  course_id?: string;
  document_id?: string;
  document_title?: string;
  metadata?: Record<string, any>;
  similarity?: number;
}

export interface ModelSection {
  assessment_id?: string;
  created_at?: string;
  description?: string;
  id?: string;
  points_per_question?: number;
  position?: number;
  target_questions?: number;
  time_limit_minutes?: number;
  title?: string;
  topic?: string;
  updated_at?: string;
  weight?: number;
}

export interface ModelUser {
  created_at?: string;
  email?: string;
  full_name?: string;
  id?: string;
  is_active?: boolean;
  updated_at?: string;
}

import type {
  AxiosInstance,
  AxiosRequestConfig,
  AxiosResponse,
  HeadersDefaults,
  ResponseType,
} from "axios";
import axios from "axios";

export type QueryParamsType = Record<string | number, any>;

export interface FullRequestParams
  extends Omit<AxiosRequestConfig, "data" | "params" | "url" | "responseType"> {
  /** set parameter to `true` for call `securityWorker` for this request */
  secure?: boolean;
  /** request path */
  path: string;
  /** content type of request body */
  type?: ContentType;
  /** query params */
  query?: QueryParamsType;
  /** format of response (i.e. response.json() -> format: "json") */
  format?: ResponseType;
  /** request body */
  body?: unknown;
}

export type RequestParams = Omit<
  FullRequestParams,
  "body" | "method" | "query" | "path"
>;

export interface ApiConfig<SecurityDataType = unknown>
  extends Omit<AxiosRequestConfig, "data" | "cancelToken"> {
  securityWorker?: (
    securityData: SecurityDataType | null,
  ) => Promise<AxiosRequestConfig | void> | AxiosRequestConfig | void;
  secure?: boolean;
  format?: ResponseType;
}

export enum ContentType {
  Json = "application/json",
  JsonApi = "application/vnd.api+json",
  FormData = "multipart/form-data",
  UrlEncoded = "application/x-www-form-urlencoded",
  Text = "text/plain",
}

export class HttpClient<SecurityDataType = unknown> {
  public instance: AxiosInstance;
  private securityData: SecurityDataType | null = null;
  private securityWorker?: ApiConfig<SecurityDataType>["securityWorker"];
  private secure?: boolean;
  private format?: ResponseType;

  constructor({
    securityWorker,
    secure,
    format,
    ...axiosConfig
  }: ApiConfig<SecurityDataType> = {}) {
    this.instance = axios.create({
      ...axiosConfig,
      baseURL: axiosConfig.baseURL || "/api",
    });
    this.secure = secure;
    this.format = format;
    this.securityWorker = securityWorker;
  }

  public setSecurityData = (data: SecurityDataType | null) => {
    this.securityData = data;
  };

  protected mergeRequestParams(
    params1: AxiosRequestConfig,
    params2?: AxiosRequestConfig,
  ): AxiosRequestConfig {
    const method = params1.method || (params2 && params2.method);

    return {
      ...this.instance.defaults,
      ...params1,
      ...(params2 || {}),
      headers: {
        ...((method &&
          this.instance.defaults.headers[
            method.toLowerCase() as keyof HeadersDefaults
          ]) ||
          {}),
        ...(params1.headers || {}),
        ...((params2 && params2.headers) || {}),
      },
    };
  }

  protected stringifyFormItem(formItem: unknown) {
    if (typeof formItem === "object" && formItem !== null) {
      return JSON.stringify(formItem);
    } else {
      return `${formItem}`;
    }
  }

  protected createFormData(input: Record<string, unknown>): FormData {
    if (input instanceof FormData) {
      return input;
    }
    return Object.keys(input || {}).reduce((formData, key) => {
      const property = input[key];
      const propertyContent: any[] =
        property instanceof Array ? property : [property];

      for (const formItem of propertyContent) {
        const isFileType = formItem instanceof Blob || formItem instanceof File;
        formData.append(
          key,
          isFileType ? formItem : this.stringifyFormItem(formItem),
        );
      }

      return formData;
    }, new FormData());
  }

  public request = async <T = any, _E = any>({
    secure,
    path,
    type,
    query,
    format,
    body,
    ...params
  }: FullRequestParams): Promise<AxiosResponse<T>> => {
    const secureParams =
      ((typeof secure === "boolean" ? secure : this.secure) &&
        this.securityWorker &&
        (await this.securityWorker(this.securityData))) ||
      {};
    const requestParams = this.mergeRequestParams(params, secureParams);
    const responseFormat = format || this.format || undefined;

    if (
      type === ContentType.FormData &&
      body &&
      body !== null &&
      typeof body === "object"
    ) {
      body = this.createFormData(body as Record<string, unknown>);
    }

    if (
      type === ContentType.Text &&
      body &&
      body !== null &&
      typeof body !== "string"
    ) {
      body = JSON.stringify(body);
    }

    return this.instance.request({
      ...requestParams,
      headers: {
        ...(requestParams.headers || {}),
        ...(type ? { "Content-Type": type } : {}),
      },
      params: query,
      responseType: responseFormat,
      data: body,
      url: path,
    });
  };
}

/**
 * @title Assessment Backend API
 * @version 1.0
 * @baseUrl /api
 * @contact
 *
 * Backend REST API service documentation.
 */
export class Api<
  SecurityDataType extends unknown,
> extends HttpClient<SecurityDataType> {
  assessments = {
    /**
     * No description
     *
     * @tags assessments
     * @name AssessmentsList
     * @summary List assessments
     * @request GET:/assessments
     * @secure
     */
    assessmentsList: (params: RequestParams = {}) =>
      this.request<ModelAssessment[], any>({
        path: `/assessments`,
        method: "GET",
        secure: true,
        format: "json",
        ...params,
      }),

    /**
     * No description
     *
     * @tags assessments
     * @name AssessmentsCreate
     * @summary Create assessment
     * @request POST:/assessments
     * @secure
     */
    assessmentsCreate: (
      request: HandlerCreateAssessmentRequest,
      params: RequestParams = {},
    ) =>
      this.request<ModelAssessment, Record<string, string>>({
        path: `/assessments`,
        method: "POST",
        body: request,
        secure: true,
        type: ContentType.Json,
        format: "json",
        ...params,
      }),

    /**
     * @description Membuat assessment draft lengkap dari topik, teks materi, dan/atau semantic search RAG. Hanya instructor/admin. Memerlukan BE_OPENROUTER_API_KEY dan BE_OPENROUTER_MODEL.
     *
     * @tags ai
     * @name GenerateCreate
     * @summary Generate assessment & questions with AI
     * @request POST:/assessments/generate
     * @secure
     */
    generateCreate: (
      request: HandlerGenerateAssessmentRequest,
      params: RequestParams = {},
    ) =>
      this.request<HandlerGenerateAssessmentResponse, Record<string, string>>({
        path: `/assessments/generate`,
        method: "POST",
        body: request,
        secure: true,
        type: ContentType.Json,
        format: "json",
        ...params,
      }),

    /**
     * No description
     *
     * @tags assessments
     * @name AssessmentsDetail
     * @summary Get assessment
     * @request GET:/assessments/{id}
     * @secure
     */
    assessmentsDetail: (id: string, params: RequestParams = {}) =>
      this.request<ModelAssessment, Record<string, string>>({
        path: `/assessments/${id}`,
        method: "GET",
        secure: true,
        format: "json",
        ...params,
      }),

    /**
     * No description
     *
     * @tags assessments
     * @name AssessmentsDelete
     * @summary Delete assessment (draft only)
     * @request DELETE:/assessments/{id}
     * @secure
     */
    assessmentsDelete: (id: string, params: RequestParams = {}) =>
      this.request<void, Record<string, string>>({
        path: `/assessments/${id}`,
        method: "DELETE",
        secure: true,
        ...params,
      }),

    /**
     * No description
     *
     * @tags assessments
     * @name AssessmentsPartialUpdate
     * @summary Update assessment (draft only)
     * @request PATCH:/assessments/{id}
     * @secure
     */
    assessmentsPartialUpdate: (
      id: string,
      request: HandlerUpdateAssessmentRequest,
      params: RequestParams = {},
    ) =>
      this.request<ModelAssessment, Record<string, string>>({
        path: `/assessments/${id}`,
        method: "PATCH",
        body: request,
        secure: true,
        type: ContentType.Json,
        format: "json",
        ...params,
      }),

    /**
     * No description
     *
     * @tags attempts
     * @name AttemptsList
     * @summary List attempts of an assessment
     * @request GET:/assessments/{id}/attempts
     * @secure
     */
    attemptsList: (id: string, params: RequestParams = {}) =>
      this.request<ModelAttemptListItem[], any>({
        path: `/assessments/${id}/attempts`,
        method: "GET",
        secure: true,
        format: "json",
        ...params,
      }),

    /**
     * @description Buat sesi pengerjaan; deadline dihitung server.
     *
     * @tags attempts
     * @name AttemptsCreate
     * @summary Start attempt
     * @request POST:/assessments/{id}/attempts
     * @secure
     */
    attemptsCreate: (id: string, params: RequestParams = {}) =>
      this.request<ModelAttempt, Record<string, string>>({
        path: `/assessments/${id}/attempts`,
        method: "POST",
        secure: true,
        format: "json",
        ...params,
      }),

    /**
     * No description
     *
     * @tags assessments
     * @name NewVersionCreate
     * @summary Create new assessment version
     * @request POST:/assessments/{id}/new-version
     * @secure
     */
    newVersionCreate: (id: string, params: RequestParams = {}) =>
      this.request<ModelAssessment, Record<string, string>>({
        path: `/assessments/${id}/new-version`,
        method: "POST",
        secure: true,
        format: "json",
        ...params,
      }),

    /**
     * No description
     *
     * @tags assessments
     * @name PublishCreate
     * @summary Publish assessment
     * @request POST:/assessments/{id}/publish
     * @secure
     */
    publishCreate: (id: string, params: RequestParams = {}) =>
      this.request<ModelAssessment, Record<string, string>>({
        path: `/assessments/${id}/publish`,
        method: "POST",
        secure: true,
        format: "json",
        ...params,
      }),

    /**
     * No description
     *
     * @tags sections
     * @name SectionsList
     * @summary List sections
     * @request GET:/assessments/{id}/sections
     * @secure
     */
    sectionsList: (id: string, params: RequestParams = {}) =>
      this.request<ModelSection[], any>({
        path: `/assessments/${id}/sections`,
        method: "GET",
        secure: true,
        format: "json",
        ...params,
      }),

    /**
     * No description
     *
     * @tags sections
     * @name SectionsCreate
     * @summary Create section
     * @request POST:/assessments/{id}/sections
     * @secure
     */
    sectionsCreate: (
      id: string,
      request: HandlerCreateSectionRequest,
      params: RequestParams = {},
    ) =>
      this.request<ModelSection, Record<string, string>>({
        path: `/assessments/${id}/sections`,
        method: "POST",
        body: request,
        secure: true,
        type: ContentType.Json,
        format: "json",
        ...params,
      }),
  };
  attempts = {
    /**
     * No description
     *
     * @tags attempts
     * @name AttemptsList
     * @summary List my attempts
     * @request GET:/attempts
     * @secure
     */
    attemptsList: (params: RequestParams = {}) =>
      this.request<ModelAttemptListItem[], any>({
        path: `/attempts`,
        method: "GET",
        secure: true,
        format: "json",
        ...params,
      }),

    /**
     * @description Tanpa is_correct/model_answer/explanation_answer/skor selama masih dikerjakan.
     *
     * @tags attempts
     * @name AttemptsDetail
     * @summary Get my attempt detail
     * @request GET:/attempts/{id}
     * @secure
     */
    attemptsDetail: (id: string, params: RequestParams = {}) =>
      this.request<ModelAttemptView, Record<string, string>>({
        path: `/attempts/${id}`,
        method: "GET",
        secure: true,
        format: "json",
        ...params,
      }),

    /**
     * @description Pilihan ganda kirim choice_ids; isian/esai kirim answer_text.
     *
     * @tags attempts
     * @name AnswersUpdate
     * @summary Save answer
     * @request PUT:/attempts/{id}/answers
     * @secure
     */
    answersUpdate: (
      id: string,
      request: HandlerSaveAnswerRequest,
      params: RequestParams = {},
    ) =>
      this.request<Record<string, string>, Record<string, string>>({
        path: `/attempts/${id}/answers`,
        method: "PUT",
        body: request,
        secure: true,
        type: ContentType.Json,
        format: "json",
        ...params,
      }),

    /**
     * @description Attempt otomatis jadi graded saat semua jawaban dinilai.
     *
     * @tags attempts
     * @name AnswersGradeCreate
     * @summary Grade an answer
     * @request POST:/attempts/{id}/answers/{answerId}/grade
     * @secure
     */
    answersGradeCreate: (
      id: string,
      answerId: string,
      request: HandlerGradeAnswerRequest,
      params: RequestParams = {},
    ) =>
      this.request<Record<string, string>, Record<string, string>>({
        path: `/attempts/${id}/answers/${answerId}/grade`,
        method: "POST",
        body: request,
        secure: true,
        type: ContentType.Json,
        format: "json",
        ...params,
      }),

    /**
     * No description
     *
     * @tags attempts
     * @name FullList
     * @summary Get attempt detail with answer keys
     * @request GET:/attempts/{id}/full
     * @secure
     */
    fullList: (id: string, params: RequestParams = {}) =>
      this.request<ModelAttemptView, Record<string, string>>({
        path: `/attempts/${id}/full`,
        method: "GET",
        secure: true,
        format: "json",
        ...params,
      }),

    /**
     * @description Lewat deadline (server) ditandai expired, bukan submitted.
     *
     * @tags attempts
     * @name SubmitCreate
     * @summary Submit attempt
     * @request POST:/attempts/{id}/submit
     * @secure
     */
    submitCreate: (id: string, params: RequestParams = {}) =>
      this.request<ModelAttempt, Record<string, string>>({
        path: `/attempts/${id}/submit`,
        method: "POST",
        secure: true,
        format: "json",
        ...params,
      }),
  };
  auth = {
    /**
     * @description Authenticate user and return JWT token
     *
     * @tags auth
     * @name LoginCreate
     * @summary Login user
     * @request POST:/auth/login
     */
    loginCreate: (request: HandlerLoginRequest, params: RequestParams = {}) =>
      this.request<HandlerLoginResponse, Record<string, string>>({
        path: `/auth/login`,
        method: "POST",
        body: request,
        type: ContentType.Json,
        format: "json",
        ...params,
      }),

    /**
     * @description Register a new user account
     *
     * @tags auth
     * @name RegisterCreate
     * @summary Register new user
     * @request POST:/auth/register
     */
    registerCreate: (
      request: HandlerRegisterRequest,
      params: RequestParams = {},
    ) =>
      this.request<ModelUser, Record<string, string>>({
        path: `/auth/register`,
        method: "POST",
        body: request,
        type: ContentType.Json,
        format: "json",
        ...params,
      }),
  };
  choices = {
    /**
     * No description
     *
     * @tags choices
     * @name ChoicesDetail
     * @summary Get choice
     * @request GET:/choices/{id}
     * @secure
     */
    choicesDetail: (id: string, params: RequestParams = {}) =>
      this.request<ModelQuestionChoice, Record<string, string>>({
        path: `/choices/${id}`,
        method: "GET",
        secure: true,
        format: "json",
        ...params,
      }),

    /**
     * No description
     *
     * @tags choices
     * @name ChoicesDelete
     * @summary Delete choice
     * @request DELETE:/choices/{id}
     * @secure
     */
    choicesDelete: (id: string, params: RequestParams = {}) =>
      this.request<void, any>({
        path: `/choices/${id}`,
        method: "DELETE",
        secure: true,
        ...params,
      }),

    /**
     * No description
     *
     * @tags choices
     * @name ChoicesPartialUpdate
     * @summary Update choice
     * @request PATCH:/choices/{id}
     * @secure
     */
    choicesPartialUpdate: (
      id: string,
      request: HandlerUpdateChoiceRequest,
      params: RequestParams = {},
    ) =>
      this.request<ModelQuestionChoice, any>({
        path: `/choices/${id}`,
        method: "PATCH",
        body: request,
        secure: true,
        type: ContentType.Json,
        format: "json",
        ...params,
      }),
  };
  courses = {
    /**
     * No description
     *
     * @tags courses
     * @name CoursesList
     * @summary List courses
     * @request GET:/courses
     * @secure
     */
    coursesList: (
      query?: {
        /** Filter by user ID */
        user_id?: string;
      },
      params: RequestParams = {},
    ) =>
      this.request<ModelCourse[], Record<string, string>>({
        path: `/courses`,
        method: "GET",
        query: query,
        secure: true,
        format: "json",
        ...params,
      }),

    /**
     * No description
     *
     * @tags courses
     * @name CoursesCreate
     * @summary Create course
     * @request POST:/courses
     * @secure
     */
    coursesCreate: (
      request: HandlerCreateCourseRequest,
      params: RequestParams = {},
    ) =>
      this.request<ModelCourse, Record<string, string>>({
        path: `/courses`,
        method: "POST",
        body: request,
        secure: true,
        type: ContentType.Json,
        format: "json",
        ...params,
      }),

    /**
     * No description
     *
     * @tags courses
     * @name CoursesDetail
     * @summary Get course
     * @request GET:/courses/{id}
     * @secure
     */
    coursesDetail: (id: string, params: RequestParams = {}) =>
      this.request<ModelCourse, Record<string, string>>({
        path: `/courses/${id}`,
        method: "GET",
        secure: true,
        format: "json",
        ...params,
      }),

    /**
     * No description
     *
     * @tags courses
     * @name CoursesDelete
     * @summary Delete course
     * @request DELETE:/courses/{id}
     * @secure
     */
    coursesDelete: (id: string, params: RequestParams = {}) =>
      this.request<void, Record<string, string>>({
        path: `/courses/${id}`,
        method: "DELETE",
        secure: true,
        ...params,
      }),

    /**
     * No description
     *
     * @tags courses
     * @name CoursesPartialUpdate
     * @summary Update course
     * @request PATCH:/courses/{id}
     * @secure
     */
    coursesPartialUpdate: (
      id: string,
      request: HandlerUpdateCourseRequest,
      params: RequestParams = {},
    ) =>
      this.request<ModelCourse, Record<string, string>>({
        path: `/courses/${id}`,
        method: "PATCH",
        body: request,
        secure: true,
        type: ContentType.Json,
        format: "json",
        ...params,
      }),

    /**
     * No description
     *
     * @tags courses
     * @name UsersList
     * @summary List course users
     * @request GET:/courses/{id}/users
     * @secure
     */
    usersList: (id: string, params: RequestParams = {}) =>
      this.request<ModelCourseUser[], any>({
        path: `/courses/${id}/users`,
        method: "GET",
        secure: true,
        format: "json",
        ...params,
      }),

    /**
     * No description
     *
     * @tags courses
     * @name UsersCreate
     * @summary Add user to course
     * @request POST:/courses/{id}/users
     * @secure
     */
    usersCreate: (
      id: string,
      request: HandlerAddCourseUserRequest,
      params: RequestParams = {},
    ) =>
      this.request<ModelCourseUser, Record<string, string>>({
        path: `/courses/${id}/users`,
        method: "POST",
        body: request,
        secure: true,
        type: ContentType.Json,
        format: "json",
        ...params,
      }),

    /**
     * No description
     *
     * @tags courses
     * @name UsersDetail
     * @summary Get course user
     * @request GET:/courses/{id}/users/{userId}
     * @secure
     */
    usersDetail: (id: string, userId: string, params: RequestParams = {}) =>
      this.request<ModelCourseUser, Record<string, string>>({
        path: `/courses/${id}/users/${userId}`,
        method: "GET",
        secure: true,
        format: "json",
        ...params,
      }),

    /**
     * No description
     *
     * @tags courses
     * @name UsersDelete
     * @summary Remove user from course
     * @request DELETE:/courses/{id}/users/{userId}
     * @secure
     */
    usersDelete: (id: string, userId: string, params: RequestParams = {}) =>
      this.request<void, Record<string, string>>({
        path: `/courses/${id}/users/${userId}`,
        method: "DELETE",
        secure: true,
        ...params,
      }),
  };
  health = {
    /**
     * @description Check service health status
     *
     * @tags health
     * @name HealthList
     * @summary Health check
     * @request GET:/health
     */
    healthList: (params: RequestParams = {}) =>
      this.request<Record<string, string>, any>({
        path: `/health`,
        method: "GET",
        format: "json",
        ...params,
      }),
  };
  questions = {
    /**
     * No description
     *
     * @tags questions
     * @name QuestionsDetail
     * @summary Get question
     * @request GET:/questions/{id}
     * @secure
     */
    questionsDetail: (id: string, params: RequestParams = {}) =>
      this.request<ModelQuestion, Record<string, string>>({
        path: `/questions/${id}`,
        method: "GET",
        secure: true,
        format: "json",
        ...params,
      }),

    /**
     * No description
     *
     * @tags questions
     * @name QuestionsDelete
     * @summary Delete question
     * @request DELETE:/questions/{id}
     * @secure
     */
    questionsDelete: (id: string, params: RequestParams = {}) =>
      this.request<void, any>({
        path: `/questions/${id}`,
        method: "DELETE",
        secure: true,
        ...params,
      }),

    /**
     * No description
     *
     * @tags questions
     * @name QuestionsPartialUpdate
     * @summary Update question
     * @request PATCH:/questions/{id}
     * @secure
     */
    questionsPartialUpdate: (
      id: string,
      request: HandlerUpdateQuestionRequest,
      params: RequestParams = {},
    ) =>
      this.request<ModelQuestion, any>({
        path: `/questions/${id}`,
        method: "PATCH",
        body: request,
        secure: true,
        type: ContentType.Json,
        format: "json",
        ...params,
      }),

    /**
     * No description
     *
     * @tags choices
     * @name ChoicesList
     * @summary List choices
     * @request GET:/questions/{id}/choices
     * @secure
     */
    choicesList: (id: string, params: RequestParams = {}) =>
      this.request<ModelQuestionChoice[], any>({
        path: `/questions/${id}/choices`,
        method: "GET",
        secure: true,
        format: "json",
        ...params,
      }),

    /**
     * No description
     *
     * @tags choices
     * @name ChoicesCreate
     * @summary Create choice
     * @request POST:/questions/{id}/choices
     * @secure
     */
    choicesCreate: (
      id: string,
      request: HandlerCreateChoiceRequest,
      params: RequestParams = {},
    ) =>
      this.request<ModelQuestionChoice, Record<string, string>>({
        path: `/questions/${id}/choices`,
        method: "POST",
        body: request,
        secure: true,
        type: ContentType.Json,
        format: "json",
        ...params,
      }),
  };
  rag = {
    /**
     * No description
     *
     * @tags rag
     * @name DocumentsList
     * @summary List RAG documents
     * @request GET:/rag/documents
     * @secure
     */
    documentsList: (
      query?: {
        /** Filter by course ID */
        course_id?: string;
        /** Filter by status (pending, processing, ready, failed) */
        status?: string;
      },
      params: RequestParams = {},
    ) =>
      this.request<ModelRagDocument[], Record<string, string>>({
        path: `/rag/documents`,
        method: "GET",
        query: query,
        secure: true,
        format: "json",
        ...params,
      }),

    /**
     * No description
     *
     * @tags rag
     * @name DocumentsCreate
     * @summary Upload and index one or more RAG documents
     * @request POST:/rag/documents
     * @secure
     */
    documentsCreate: (
      data: {
        /**
         * Document files (.txt, .md, .markdown, .pdf); supports multiple files
         * @format binary
         */
        files: File;
        /** Optional course ID */
        course_id?: string;
        /** Optional JSON metadata object */
        metadata?: string;
      },
      params: RequestParams = {},
    ) =>
      this.request<HandlerBatchUploadRagResponse, Record<string, string>>({
        path: `/rag/documents`,
        method: "POST",
        body: data,
        secure: true,
        type: ContentType.FormData,
        format: "json",
        ...params,
      }),

    /**
     * No description
     *
     * @tags rag
     * @name DocumentsTextCreate
     * @summary Create and index RAG document from JSON text
     * @request POST:/rag/documents/text
     * @secure
     */
    documentsTextCreate: (
      request: HandlerCreateRagDocumentRequest,
      params: RequestParams = {},
    ) =>
      this.request<ModelRagDocument, Record<string, string>>({
        path: `/rag/documents/text`,
        method: "POST",
        body: request,
        secure: true,
        type: ContentType.Json,
        format: "json",
        ...params,
      }),

    /**
     * No description
     *
     * @tags rag
     * @name DocumentsDetail
     * @summary Get RAG document
     * @request GET:/rag/documents/{id}
     * @secure
     */
    documentsDetail: (id: string, params: RequestParams = {}) =>
      this.request<ModelRagDocument, Record<string, string>>({
        path: `/rag/documents/${id}`,
        method: "GET",
        secure: true,
        format: "json",
        ...params,
      }),

    /**
     * No description
     *
     * @tags rag
     * @name DocumentsDelete
     * @summary Delete RAG document
     * @request DELETE:/rag/documents/{id}
     * @secure
     */
    documentsDelete: (id: string, params: RequestParams = {}) =>
      this.request<void, Record<string, string>>({
        path: `/rag/documents/${id}`,
        method: "DELETE",
        secure: true,
        ...params,
      }),

    /**
     * No description
     *
     * @tags rag
     * @name DocumentsReindexCreate
     * @summary Reindex RAG document
     * @request POST:/rag/documents/{id}/reindex
     * @secure
     */
    documentsReindexCreate: (id: string, params: RequestParams = {}) =>
      this.request<ModelRagDocument, Record<string, string>>({
        path: `/rag/documents/${id}/reindex`,
        method: "POST",
        secure: true,
        format: "json",
        ...params,
      }),

    /**
     * No description
     *
     * @tags rag
     * @name SearchCreate
     * @summary Semantic search RAG documents
     * @request POST:/rag/search
     * @secure
     */
    searchCreate: (
      request: HandlerSearchRagRequest,
      params: RequestParams = {},
    ) =>
      this.request<HandlerSearchRagResponse, Record<string, string>>({
        path: `/rag/search`,
        method: "POST",
        body: request,
        secure: true,
        type: ContentType.Json,
        format: "json",
        ...params,
      }),
  };
  sections = {
    /**
     * No description
     *
     * @tags sections
     * @name SectionsDetail
     * @summary Get section
     * @request GET:/sections/{id}
     * @secure
     */
    sectionsDetail: (id: string, params: RequestParams = {}) =>
      this.request<ModelSection, Record<string, string>>({
        path: `/sections/${id}`,
        method: "GET",
        secure: true,
        format: "json",
        ...params,
      }),

    /**
     * No description
     *
     * @tags sections
     * @name SectionsDelete
     * @summary Delete section
     * @request DELETE:/sections/{id}
     * @secure
     */
    sectionsDelete: (id: string, params: RequestParams = {}) =>
      this.request<void, any>({
        path: `/sections/${id}`,
        method: "DELETE",
        secure: true,
        ...params,
      }),

    /**
     * No description
     *
     * @tags sections
     * @name SectionsPartialUpdate
     * @summary Update section
     * @request PATCH:/sections/{id}
     * @secure
     */
    sectionsPartialUpdate: (
      id: string,
      request: HandlerUpdateSectionRequest,
      params: RequestParams = {},
    ) =>
      this.request<ModelSection, any>({
        path: `/sections/${id}`,
        method: "PATCH",
        body: request,
        secure: true,
        type: ContentType.Json,
        format: "json",
        ...params,
      }),

    /**
     * No description
     *
     * @tags questions
     * @name QuestionsList
     * @summary List questions
     * @request GET:/sections/{id}/questions
     * @secure
     */
    questionsList: (id: string, params: RequestParams = {}) =>
      this.request<ModelQuestion[], any>({
        path: `/sections/${id}/questions`,
        method: "GET",
        secure: true,
        format: "json",
        ...params,
      }),

    /**
     * No description
     *
     * @tags questions
     * @name QuestionsCreate
     * @summary Create question
     * @request POST:/sections/{id}/questions
     * @secure
     */
    questionsCreate: (
      id: string,
      request: HandlerCreateQuestionRequest,
      params: RequestParams = {},
    ) =>
      this.request<ModelQuestion, Record<string, string>>({
        path: `/sections/${id}/questions`,
        method: "POST",
        body: request,
        secure: true,
        type: ContentType.Json,
        format: "json",
        ...params,
      }),
  };
  users = {
    /**
     * No description
     *
     * @tags users
     * @name UsersList
     * @summary List users
     * @request GET:/users
     * @secure
     */
    usersList: (params: RequestParams = {}) =>
      this.request<ModelUser[], Record<string, string>>({
        path: `/users`,
        method: "GET",
        secure: true,
        format: "json",
        ...params,
      }),

    /**
     * @description Get profile information of authenticated user
     *
     * @tags users
     * @name GetUsers
     * @summary Get current user
     * @request GET:/users/me
     * @secure
     */
    getUsers: (params: RequestParams = {}) =>
      this.request<ModelUser, Record<string, string>>({
        path: `/users/me`,
        method: "GET",
        secure: true,
        format: "json",
        ...params,
      }),
  };
}
