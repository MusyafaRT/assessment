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
export var ModelRagSourceType;
(function (ModelRagSourceType) {
    ModelRagSourceType["RagSourceText"] = "text";
    ModelRagSourceType["RagSourceMarkdown"] = "markdown";
    ModelRagSourceType["RagSourcePDF"] = "pdf";
})(ModelRagSourceType || (ModelRagSourceType = {}));
export var ModelRagDocumentStatus;
(function (ModelRagDocumentStatus) {
    ModelRagDocumentStatus["RagStatusPending"] = "pending";
    ModelRagDocumentStatus["RagStatusProcessing"] = "processing";
    ModelRagDocumentStatus["RagStatusReady"] = "ready";
    ModelRagDocumentStatus["RagStatusFailed"] = "failed";
})(ModelRagDocumentStatus || (ModelRagDocumentStatus = {}));
import axios from "axios";
export var ContentType;
(function (ContentType) {
    ContentType["Json"] = "application/json";
    ContentType["JsonApi"] = "application/vnd.api+json";
    ContentType["FormData"] = "multipart/form-data";
    ContentType["UrlEncoded"] = "application/x-www-form-urlencoded";
    ContentType["Text"] = "text/plain";
})(ContentType || (ContentType = {}));
export class HttpClient {
    instance;
    securityData = null;
    securityWorker;
    secure;
    format;
    constructor({ securityWorker, secure, format, ...axiosConfig } = {}) {
        this.instance = axios.create({
            ...axiosConfig,
            baseURL: axiosConfig.baseURL || "/api",
        });
        this.secure = secure;
        this.format = format;
        this.securityWorker = securityWorker;
    }
    setSecurityData = (data) => {
        this.securityData = data;
    };
    mergeRequestParams(params1, params2) {
        const method = params1.method || (params2 && params2.method);
        return {
            ...this.instance.defaults,
            ...params1,
            ...(params2 || {}),
            headers: {
                ...((method &&
                    this.instance.defaults.headers[method.toLowerCase()]) ||
                    {}),
                ...(params1.headers || {}),
                ...((params2 && params2.headers) || {}),
            },
        };
    }
    stringifyFormItem(formItem) {
        if (typeof formItem === "object" && formItem !== null) {
            return JSON.stringify(formItem);
        }
        else {
            return `${formItem}`;
        }
    }
    createFormData(input) {
        if (input instanceof FormData) {
            return input;
        }
        return Object.keys(input || {}).reduce((formData, key) => {
            const property = input[key];
            const propertyContent = property instanceof Array ? property : [property];
            for (const formItem of propertyContent) {
                const isFileType = formItem instanceof Blob || formItem instanceof File;
                formData.append(key, isFileType ? formItem : this.stringifyFormItem(formItem));
            }
            return formData;
        }, new FormData());
    }
    request = async ({ secure, path, type, query, format, body, ...params }) => {
        const secureParams = ((typeof secure === "boolean" ? secure : this.secure) &&
            this.securityWorker &&
            (await this.securityWorker(this.securityData))) ||
            {};
        const requestParams = this.mergeRequestParams(params, secureParams);
        const responseFormat = format || this.format || undefined;
        if (type === ContentType.FormData &&
            body &&
            body !== null &&
            typeof body === "object") {
            body = this.createFormData(body);
        }
        if (type === ContentType.Text &&
            body &&
            body !== null &&
            typeof body !== "string") {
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
export class Api extends HttpClient {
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
        assessmentsList: (params = {}) => this.request({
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
        assessmentsCreate: (request, params = {}) => this.request({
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
        generateCreate: (request, params = {}) => this.request({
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
        assessmentsDetail: (id, params = {}) => this.request({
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
        assessmentsDelete: (id, params = {}) => this.request({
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
        assessmentsPartialUpdate: (id, request, params = {}) => this.request({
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
        attemptsList: (id, params = {}) => this.request({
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
        attemptsCreate: (id, params = {}) => this.request({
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
        newVersionCreate: (id, params = {}) => this.request({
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
        publishCreate: (id, params = {}) => this.request({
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
        sectionsList: (id, params = {}) => this.request({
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
        sectionsCreate: (id, request, params = {}) => this.request({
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
        attemptsList: (params = {}) => this.request({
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
        attemptsDetail: (id, params = {}) => this.request({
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
        answersUpdate: (id, request, params = {}) => this.request({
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
        answersGradeCreate: (id, answerId, request, params = {}) => this.request({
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
        fullList: (id, params = {}) => this.request({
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
        submitCreate: (id, params = {}) => this.request({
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
        loginCreate: (request, params = {}) => this.request({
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
        registerCreate: (request, params = {}) => this.request({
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
        choicesDetail: (id, params = {}) => this.request({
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
        choicesDelete: (id, params = {}) => this.request({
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
        choicesPartialUpdate: (id, request, params = {}) => this.request({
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
        coursesList: (query, params = {}) => this.request({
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
        coursesCreate: (request, params = {}) => this.request({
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
        coursesDetail: (id, params = {}) => this.request({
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
        coursesDelete: (id, params = {}) => this.request({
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
        coursesPartialUpdate: (id, request, params = {}) => this.request({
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
        usersList: (id, params = {}) => this.request({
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
        usersCreate: (id, request, params = {}) => this.request({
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
        usersDetail: (id, userId, params = {}) => this.request({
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
        usersDelete: (id, userId, params = {}) => this.request({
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
        healthList: (params = {}) => this.request({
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
        questionsDetail: (id, params = {}) => this.request({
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
        questionsDelete: (id, params = {}) => this.request({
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
        questionsPartialUpdate: (id, request, params = {}) => this.request({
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
        choicesList: (id, params = {}) => this.request({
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
        choicesCreate: (id, request, params = {}) => this.request({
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
        documentsList: (query, params = {}) => this.request({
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
        documentsCreate: (data, params = {}) => this.request({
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
        documentsTextCreate: (request, params = {}) => this.request({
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
        documentsDetail: (id, params = {}) => this.request({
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
        documentsDelete: (id, params = {}) => this.request({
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
        documentsReindexCreate: (id, params = {}) => this.request({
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
        searchCreate: (request, params = {}) => this.request({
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
        sectionsDetail: (id, params = {}) => this.request({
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
        sectionsDelete: (id, params = {}) => this.request({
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
        sectionsPartialUpdate: (id, request, params = {}) => this.request({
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
        questionsList: (id, params = {}) => this.request({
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
        questionsCreate: (id, request, params = {}) => this.request({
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
        usersList: (params = {}) => this.request({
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
        getUsers: (params = {}) => this.request({
            path: `/users/me`,
            method: "GET",
            secure: true,
            format: "json",
            ...params,
        }),
    };
}
