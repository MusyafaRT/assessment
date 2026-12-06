const STORAGE_KEY = 'assessment-store-v1';
const SEED_COURSES = [
    {
        id: 'c-db101',
        code: 'DB101',
        name: 'Introduction to Databases',
        instructor: 'Dr. Nadia Kusuma',
        status: 'Active',
        description: 'Relational database concepts, normalization, and foundational SQL.',
    },
    {
        id: 'c-al201',
        code: 'AL201',
        name: 'Algorithms & Data Structures',
        instructor: 'Prof. Hendra Wijaya',
        status: 'Active',
        description: 'Complexity analysis, linear structures, trees, and graph traversal.',
    },
    {
        id: 'c-cn301',
        code: 'CN301',
        name: 'Computer Networks',
        instructor: 'Dr. Rina Pratama',
        status: 'Draft',
        description: 'Network architecture, TCP/IP protocols, and routing fundamentals.',
    },
];
const SEED_ASSESSMENTS = [
    {
        id: 'a-db-midterm',
        courseId: 'c-db101',
        title: 'Midterm Exam',
        description: 'Covers relational concepts, normal forms (1NF–BCNF), and SQL aggregation.',
        status: 'Published',
        durationMinutes: 45,
        passingScore: 70,
        openAt: '',
        closeAt: '',
    },
    {
        id: 'a-db-quiz1',
        courseId: 'c-db101',
        title: 'Chapter 1 Quiz',
        description: 'Quick check on DBMS architecture, keys, and schema definitions.',
        status: 'Published',
        durationMinutes: 15,
        passingScore: 70,
        openAt: '',
        closeAt: '',
    },
    {
        id: 'a-db-final',
        courseId: 'c-db101',
        title: 'Final Exam',
        description: 'Transactions, ACID properties, concurrency control, and query plans.',
        status: 'Draft',
        durationMinutes: 90,
        passingScore: 70,
        openAt: '',
        closeAt: '',
    },
    {
        id: 'a-al-midterm',
        courseId: 'c-al201',
        title: 'Algorithms Midterm',
        description: 'Asymptotic notation, recurrence relations, trees, and shortest paths.',
        status: 'Published',
        durationMinutes: 60,
        passingScore: 75,
        openAt: '',
        closeAt: '',
    },
];
const SEED_SECTIONS = [
    { id: 's-1', assessmentId: 'a-db-midterm', name: 'Core concepts', weight: 30, order: 1 },
    { id: 's-2', assessmentId: 'a-db-midterm', name: 'Normalization', weight: 40, order: 2 },
    { id: 's-3', assessmentId: 'a-db-midterm', name: 'SQL queries', weight: 30, order: 3 },
    { id: 's-4', assessmentId: 'a-db-quiz1', name: 'DBMS fundamentals', weight: 100, order: 1 },
    { id: 's-5', assessmentId: 'a-db-final', name: 'Transactions & concurrency', weight: 50, order: 1 },
    { id: 's-6', assessmentId: 'a-db-final', name: 'Query optimization', weight: 50, order: 2 },
    { id: 's-7', assessmentId: 'a-al-midterm', name: 'Time complexity', weight: 40, order: 1 },
    { id: 's-8', assessmentId: 'a-al-midterm', name: 'Trees & graphs', weight: 60, order: 2 },
];
const SEED_QUESTIONS = [
    {
        id: 'q-1',
        sectionId: 's-1',
        text: 'Which key uniquely identifies each tuple in a relation and cannot contain NULL values?',
        weight: 10,
        type: 'single',
        explanation: 'A primary key enforces entity integrity: every row must have a unique, non-null identifier.',
        choices: [
            { id: 'ch-1-1', text: 'Foreign key', isKey: false },
            { id: 'ch-1-2', text: 'Primary key', isKey: true },
            { id: 'ch-1-3', text: 'Alternate key', isKey: false },
            { id: 'ch-1-4', text: 'Composite index', isKey: false },
        ],
    },
    {
        id: 'q-2',
        sectionId: 's-1',
        text: 'Which of the following are valid properties of a relational database table? (Select all that apply.)',
        weight: 10,
        type: 'multiple',
        explanation: 'In the relational model, column names are unique and row order is insignificant.',
        choices: [
            { id: 'ch-2-1', text: 'Each column has a distinct name', isKey: true },
            { id: 'ch-2-2', text: 'Row ordering carries semantic meaning', isKey: false },
            { id: 'ch-2-3', text: 'Values in a column share the same domain', isKey: true },
            { id: 'ch-2-4', text: 'Duplicate rows are always required', isKey: false },
        ],
    },
    {
        id: 'q-3',
        sectionId: 's-2',
        text: 'What is the primary requirement for a relation to satisfy First Normal Form (1NF)?',
        weight: 10,
        type: 'single',
        explanation: '1NF requires atomic (indivisible) attribute values with no repeating groups.',
        choices: [
            { id: 'ch-3-1', text: 'Every attribute contains only atomic values', isKey: true },
            { id: 'ch-3-2', text: 'No transitive dependencies exist', isKey: false },
            { id: 'ch-3-3', text: 'All attributes are candidate keys', isKey: false },
            { id: 'ch-3-4', text: 'No partial dependencies exist', isKey: false },
        ],
    },
    {
        id: 'q-4',
        sectionId: 's-2',
        text: 'Consider relation R(A, B, C) with functional dependencies A -> B and B -> C. Which normal form does R violate first?',
        weight: 15,
        type: 'single',
        explanation: 'A -> B -> C is a transitive dependency on the candidate key A, which violates 3NF.',
        choices: [
            { id: 'ch-4-1', text: '1NF', isKey: false },
            { id: 'ch-4-2', text: '2NF', isKey: false },
            { id: 'ch-4-3', text: '3NF', isKey: true },
            { id: 'ch-4-4', text: 'BCNF', isKey: false },
        ],
    },
    {
        id: 'q-5',
        sectionId: 's-2',
        text: 'A functional dependency X -> Y is called trivial when...',
        weight: 10,
        type: 'single',
        explanation: 'If Y is a subset of X, X -> Y always holds regardless of the data.',
        choices: [
            { id: 'ch-5-1', text: 'Y is a subset of X', isKey: true },
            { id: 'ch-5-2', text: 'X is a subset of Y', isKey: false },
            { id: 'ch-5-3', text: 'X and Y are disjoint', isKey: false },
        ],
    },
    {
        id: 'q-6',
        sectionId: 's-3',
        text: 'Which SQL clause is used to filter aggregated results produced by GROUP BY?',
        weight: 15,
        type: 'single',
        explanation: 'WHERE filters rows before grouping; HAVING filters groups after aggregation.',
        choices: [
            { id: 'ch-6-1', text: 'WHERE', isKey: false },
            { id: 'ch-6-2', text: 'HAVING', isKey: true },
            { id: 'ch-6-3', text: 'ORDER BY', isKey: false },
            { id: 'ch-6-4', text: 'DISTINCT', isKey: false },
        ],
    },
    {
        id: 'q-7',
        sectionId: 's-3',
        text: 'Which JOIN returns all rows from the left table and matching rows from the right table?',
        weight: 15,
        type: 'single',
        explanation: 'LEFT OUTER JOIN preserves unmatched rows from the left table with NULLs on the right.',
        choices: [
            { id: 'ch-7-1', text: 'INNER JOIN', isKey: false },
            { id: 'ch-7-2', text: 'LEFT JOIN', isKey: true },
            { id: 'ch-7-3', text: 'CROSS JOIN', isKey: false },
        ],
    },
    {
        id: 'q-8',
        sectionId: 's-3',
        text: 'Which SQL keyword removes duplicate rows from a SELECT result set?',
        weight: 15,
        type: 'single',
        explanation: 'SELECT DISTINCT deduplicates identical result rows.',
        choices: [
            { id: 'ch-8-1', text: 'UNIQUE', isKey: false },
            { id: 'ch-8-2', text: 'DISTINCT', isKey: true },
            { id: 'ch-8-3', text: 'GROUP', isKey: false },
        ],
    },
    {
        id: 'q-9',
        sectionId: 's-4',
        text: 'What does DDL stand for in SQL?',
        weight: 10,
        type: 'single',
        explanation: 'DDL (Data Definition Language) includes CREATE, ALTER, and DROP.',
        choices: [
            { id: 'ch-9-1', text: 'Data Definition Language', isKey: true },
            { id: 'ch-9-2', text: 'Data Distribution Layer', isKey: false },
            { id: 'ch-9-3', text: 'Dynamic Data Logic', isKey: false },
        ],
    },
    {
        id: 'q-10',
        sectionId: 's-4',
        text: 'Which constraint ensures that a column value matches a primary key in another table?',
        weight: 10,
        type: 'single',
        explanation: 'A foreign key enforces referential integrity between two tables.',
        choices: [
            { id: 'ch-10-1', text: 'CHECK', isKey: false },
            { id: 'ch-10-2', text: 'FOREIGN KEY', isKey: true },
            { id: 'ch-10-3', text: 'DEFAULT', isKey: false },
        ],
    },
    {
        id: 'q-11',
        sectionId: 's-4',
        text: 'Which level of database abstraction describes how data is physically stored on disk?',
        weight: 10,
        type: 'single',
        explanation: 'The physical (internal) level defines storage structures and access paths.',
        choices: [
            { id: 'ch-11-1', text: 'External view level', isKey: false },
            { id: 'ch-11-2', text: 'Logical conceptual level', isKey: false },
            { id: 'ch-11-3', text: 'Physical internal level', isKey: true },
        ],
    },
    {
        id: 'q-12',
        sectionId: 's-5',
        text: 'Which ACID property guarantees that a committed transaction persists even after a power failure?',
        weight: 10,
        type: 'single',
        explanation: 'Durability ensures committed changes survive system crashes.',
        choices: [
            { id: 'ch-12-1', text: 'Atomicity', isKey: false },
            { id: 'ch-12-2', text: 'Consistency', isKey: false },
            { id: 'ch-12-3', text: 'Durability', isKey: true },
        ],
    },
    {
        id: 'q-13',
        sectionId: 's-6',
        text: 'Which index structure is most commonly used for range queries in relational databases?',
        weight: 10,
        type: 'single',
        explanation: 'B+ Trees keep keys sorted in leaf nodes linked sequentially, making range scans fast.',
        choices: [
            { id: 'ch-13-1', text: 'Hash index', isKey: false },
            { id: 'ch-13-2', text: 'B+ Tree', isKey: true },
            { id: 'ch-13-3', text: 'Bitmap only', isKey: false },
        ],
    },
    {
        id: 'q-14',
        sectionId: 's-7',
        text: 'What is the worst-case time complexity of binary search on a sorted array of n elements?',
        weight: 10,
        type: 'single',
        explanation: 'Binary search halves the search interval each step, giving O(log n).',
        choices: [
            { id: 'ch-14-1', text: 'O(1)', isKey: false },
            { id: 'ch-14-2', text: 'O(log n)', isKey: true },
            { id: 'ch-14-3', text: 'O(n)', isKey: false },
            { id: 'ch-14-4', text: 'O(n log n)', isKey: false },
        ],
    },
    {
        id: 'q-15',
        sectionId: 's-7',
        text: 'Which sorting algorithm has O(n log n) worst-case time complexity?',
        weight: 10,
        type: 'single',
        explanation: 'Merge sort guarantees O(n log n) in best, average, and worst cases.',
        choices: [
            { id: 'ch-15-1', text: 'Insertion sort', isKey: false },
            { id: 'ch-15-2', text: 'Merge sort', isKey: true },
            { id: 'ch-15-3', text: 'Bubble sort', isKey: false },
        ],
    },
    {
        id: 'q-16',
        sectionId: 's-8',
        text: 'Which traversal of a Binary Search Tree visits nodes in non-decreasing sorted order?',
        weight: 10,
        type: 'single',
        explanation: 'In-order traversal (left, root, right) outputs BST keys in sorted order.',
        choices: [
            { id: 'ch-16-1', text: 'Pre-order', isKey: false },
            { id: 'ch-16-2', text: 'In-order', isKey: true },
            { id: 'ch-16-3', text: 'Post-order', isKey: false },
        ],
    },
    {
        id: 'q-17',
        sectionId: 's-8',
        text: 'Which algorithm finds shortest paths from a single source in a graph with non-negative edge weights?',
        weight: 10,
        type: 'single',
        explanation: "Dijkstra's algorithm computes single-source shortest paths when all edge weights are >= 0.",
        choices: [
            { id: 'ch-17-1', text: "Dijkstra's algorithm", isKey: true },
            { id: 'ch-17-2', text: "Kruskal's algorithm", isKey: false },
            { id: 'ch-17-3', text: 'Topological sort', isKey: false },
        ],
    },
];
function loadInitialState() {
    if (typeof localStorage !== 'undefined') {
        try {
            const raw = localStorage.getItem(STORAGE_KEY);
            if (raw) {
                const parsed = JSON.parse(raw);
                if (parsed.courses && parsed.assessments && parsed.sections && parsed.questions) {
                    return {
                        session: parsed.session ?? null,
                        courses: parsed.courses,
                        assessments: parsed.assessments,
                        sections: parsed.sections,
                        questions: parsed.questions,
                        attempts: parsed.attempts ?? {},
                    };
                }
            }
        }
        catch {
            // Ignore corrupt storage and fall back to seed data.
        }
    }
    return {
        session: null,
        courses: SEED_COURSES,
        assessments: SEED_ASSESSMENTS,
        sections: SEED_SECTIONS,
        questions: SEED_QUESTIONS,
        attempts: {},
    };
}
let idCounter = 1000;
const nextId = (prefix) => `${prefix}-${Date.now()}-${++idCounter}`;
class AssessmentStore {
    session = $state(null);
    courses = $state([]);
    assessments = $state([]);
    sections = $state([]);
    questions = $state([]);
    attempts = $state({});
    constructor() {
        const initial = loadInitialState();
        this.session = initial.session;
        this.courses = initial.courses;
        this.assessments = initial.assessments;
        this.sections = initial.sections;
        this.questions = initial.questions;
        this.attempts = initial.attempts;
    }
    persist() {
        if (typeof localStorage === 'undefined')
            return;
        try {
            localStorage.setItem(STORAGE_KEY, JSON.stringify({
                session: this.session,
                courses: this.courses,
                assessments: this.assessments,
                sections: this.sections,
                questions: this.questions,
                attempts: this.attempts,
            }));
        }
        catch {
            // Ignore quota errors.
        }
    }
    resetDemoData() {
        this.courses = SEED_COURSES;
        this.assessments = SEED_ASSESSMENTS;
        this.sections = SEED_SECTIONS;
        this.questions = SEED_QUESTIONS;
        this.attempts = {};
        this.persist();
    }
    // ===== Auth =====
    login(user) {
        this.session = user;
        this.persist();
    }
    logout() {
        this.session = null;
        this.persist();
    }
    switchRole(role) {
        if (!this.session)
            return;
        this.session = { ...this.session, role };
        this.persist();
    }
    // ===== Queries =====
    getCourse(courseId) {
        return this.courses.find((c) => c.id === courseId);
    }
    getAssessment(assessmentId) {
        return this.assessments.find((a) => a.id === assessmentId);
    }
    getAssessmentsByCourse(courseId) {
        return this.assessments.filter((a) => a.courseId === courseId);
    }
    getPublishedAssessments() {
        return this.assessments.filter((a) => a.status === 'Published');
    }
    getSectionsByAssessment(assessmentId) {
        return this.sections
            .filter((s) => s.assessmentId === assessmentId)
            .sort((a, b) => a.order - b.order);
    }
    getSection(sectionId) {
        return this.sections.find((s) => s.id === sectionId);
    }
    getQuestionsBySection(sectionId) {
        return this.questions.filter((q) => q.sectionId === sectionId);
    }
    getQuestion(questionId) {
        return this.questions.find((q) => q.id === questionId);
    }
    getQuestionsByAssessment(assessmentId) {
        const orderedSections = this.getSectionsByAssessment(assessmentId);
        const result = [];
        let num = 1;
        for (const sec of orderedSections) {
            const qs = this.getQuestionsBySection(sec.id);
            for (const q of qs) {
                result.push({ question: q, sectionName: sec.name || 'Untitled section', globalNumber: num++ });
            }
        }
        return result;
    }
    getAttempt(assessmentId) {
        return this.attempts[assessmentId];
    }
    // ===== Course CRUD =====
    createCourse(input) {
        const created = { id: nextId('c'), ...input };
        this.courses = [...this.courses, created];
        this.persist();
        return created;
    }
    updateCourse(id, patch) {
        this.courses = this.courses.map((c) => (c.id === id ? { ...c, ...patch } : c));
        this.persist();
    }
    archiveCourse(id) {
        this.updateCourse(id, { status: 'Archived' });
    }
    deleteCourse(id) {
        this.courses = this.courses.filter((c) => c.id !== id);
        this.persist();
    }
    // ===== Assessment CRUD =====
    createAssessment(courseId) {
        const created = {
            id: nextId('a'),
            courseId,
            title: 'New assessment',
            description: '',
            status: 'Draft',
            durationMinutes: 45,
            passingScore: 70,
            openAt: '',
            closeAt: '',
        };
        const defaultSection = {
            id: nextId('s'),
            assessmentId: created.id,
            name: 'Section 1',
            weight: 100,
            order: 1,
        };
        this.assessments = [...this.assessments, created];
        this.sections = [...this.sections, defaultSection];
        this.persist();
        return created;
    }
    updateAssessment(id, patch) {
        this.assessments = this.assessments.map((a) => (a.id === id ? { ...a, ...patch } : a));
        this.persist();
    }
    togglePublishAssessment(id) {
        const assessment = this.getAssessment(id);
        if (!assessment)
            return { ok: false, error: 'Assessment not found.' };
        if (assessment.status === 'Published') {
            this.updateAssessment(id, { status: 'Draft' });
            return { ok: true };
        }
        const secs = this.getSectionsByAssessment(id);
        const totalWeight = secs.reduce((sum, s) => sum + (Number(s.weight) || 0), 0);
        if (secs.length === 0 || totalWeight !== 100) {
            return {
                ok: false,
                error: 'Section weights must total 100% before publishing.',
            };
        }
        const qs = this.getQuestionsByAssessment(id);
        if (qs.length === 0) {
            return {
                ok: false,
                error: 'Add at least one question before publishing.',
            };
        }
        const missingKey = qs.some((item) => !item.question.choices.some((c) => c.isKey));
        if (missingKey) {
            return {
                ok: false,
                error: 'Every question must have at least one answer key before publishing.',
            };
        }
        this.updateAssessment(id, { status: 'Published' });
        return { ok: true };
    }
    deleteAssessment(id) {
        const sectionIds = new Set(this.sections.filter((s) => s.assessmentId === id).map((s) => s.id));
        this.assessments = this.assessments.filter((a) => a.id !== id);
        this.sections = this.sections.filter((s) => s.assessmentId !== id);
        this.questions = this.questions.filter((q) => !sectionIds.has(q.sectionId));
        const nextAttempts = { ...this.attempts };
        delete nextAttempts[id];
        this.attempts = nextAttempts;
        this.persist();
    }
    // ===== Section CRUD =====
    createSection(assessmentId) {
        const existing = this.getSectionsByAssessment(assessmentId);
        const maxOrder = existing.reduce((m, s) => Math.max(m, s.order), 0);
        const created = {
            id: nextId('s'),
            assessmentId,
            name: `Section ${existing.length + 1}`,
            weight: 0,
            order: maxOrder + 1,
        };
        this.sections = [...this.sections, created];
        this.persist();
        return created;
    }
    updateSection(id, patch) {
        this.sections = this.sections.map((s) => (s.id === id ? { ...s, ...patch } : s));
        this.persist();
    }
    moveSection(assessmentId, sectionId, dir) {
        const list = this.getSectionsByAssessment(assessmentId);
        const idx = list.findIndex((s) => s.id === sectionId);
        const targetIdx = dir === 'up' ? idx - 1 : idx + 1;
        if (idx < 0 || targetIdx < 0 || targetIdx >= list.length)
            return;
        const current = list[idx];
        const swapWith = list[targetIdx];
        this.sections = this.sections.map((s) => {
            if (s.id === current.id)
                return { ...s, order: swapWith.order };
            if (s.id === swapWith.id)
                return { ...s, order: current.order };
            return s;
        });
        this.persist();
    }
    deleteSection(id) {
        this.sections = this.sections.filter((s) => s.id !== id);
        this.questions = this.questions.filter((q) => q.sectionId !== id);
        this.persist();
    }
    // ===== Question & Choice CRUD =====
    createQuestion(sectionId) {
        const created = {
            id: nextId('q'),
            sectionId,
            text: '',
            weight: 10,
            type: 'single',
            explanation: '',
            choices: [
                { id: nextId('ch'), text: '', isKey: true },
                { id: nextId('ch'), text: '', isKey: false },
            ],
        };
        this.questions = [...this.questions, created];
        this.persist();
        return created;
    }
    updateQuestion(id, patch) {
        this.questions = this.questions.map((q) => {
            if (q.id !== id)
                return q;
            const next = { ...q, ...patch };
            if (patch.type === 'single') {
                let keptFirst = false;
                next.choices = next.choices.map((c) => {
                    if (c.isKey && !keptFirst) {
                        keptFirst = true;
                        return c;
                    }
                    return { ...c, isKey: false };
                });
            }
            return next;
        });
        this.persist();
    }
    deleteQuestion(id) {
        this.questions = this.questions.filter((q) => q.id !== id);
        this.persist();
    }
    addChoice(questionId) {
        this.questions = this.questions.map((q) => q.id === questionId
            ? { ...q, choices: [...q.choices, { id: nextId('ch'), text: '', isKey: false }] }
            : q);
        this.persist();
    }
    updateChoiceText(questionId, choiceId, text) {
        this.questions = this.questions.map((q) => q.id === questionId
            ? {
                ...q,
                choices: q.choices.map((c) => (c.id === choiceId ? { ...c, text } : c)),
            }
            : q);
        this.persist();
    }
    toggleChoiceKey(questionId, choiceId) {
        this.questions = this.questions.map((q) => {
            if (q.id !== questionId)
                return q;
            if (q.type === 'single') {
                return {
                    ...q,
                    choices: q.choices.map((c) => ({ ...c, isKey: c.id === choiceId })),
                };
            }
            return {
                ...q,
                choices: q.choices.map((c) => c.id === choiceId ? { ...c, isKey: !c.isKey } : c),
            };
        });
        this.persist();
    }
    deleteChoice(questionId, choiceId) {
        this.questions = this.questions.map((q) => {
            if (q.id !== questionId || q.choices.length <= 2)
                return q;
            return {
                ...q,
                choices: q.choices.filter((c) => c.id !== choiceId),
            };
        });
        this.persist();
    }
    // ===== Attempt & Worksheet =====
    startOrResumeAttempt(assessmentId) {
        const existing = this.attempts[assessmentId];
        if (existing)
            return existing;
        const assessment = this.getAssessment(assessmentId);
        const created = {
            assessmentId,
            answers: {},
            flagged: {},
            secondsLeft: (assessment?.durationMinutes ?? 30) * 60,
            status: 'in_progress',
        };
        this.attempts = { ...this.attempts, [assessmentId]: created };
        this.persist();
        return created;
    }
    toggleAnswer(assessmentId, questionId, choiceId, type) {
        const attempt = this.attempts[assessmentId];
        if (!attempt || attempt.status === 'submitted')
            return;
        const current = attempt.answers[questionId] ?? [];
        let nextSelected;
        if (type === 'single') {
            nextSelected = [choiceId];
        }
        else {
            nextSelected = current.includes(choiceId)
                ? current.filter((id) => id !== choiceId)
                : [...current, choiceId];
        }
        const nextAnswers = { ...attempt.answers };
        if (nextSelected.length === 0) {
            delete nextAnswers[questionId];
        }
        else {
            nextAnswers[questionId] = nextSelected;
        }
        this.attempts = {
            ...this.attempts,
            [assessmentId]: { ...attempt, answers: nextAnswers },
        };
        this.persist();
    }
    toggleFlag(assessmentId, questionId) {
        const attempt = this.attempts[assessmentId];
        if (!attempt || attempt.status === 'submitted')
            return;
        this.attempts = {
            ...this.attempts,
            [assessmentId]: {
                ...attempt,
                flagged: { ...attempt.flagged, [questionId]: !attempt.flagged[questionId] },
            },
        };
        this.persist();
    }
    decrementTimer(assessmentId) {
        const attempt = this.attempts[assessmentId];
        if (!attempt || attempt.status === 'submitted' || attempt.secondsLeft <= 0)
            return;
        this.attempts = {
            ...this.attempts,
            [assessmentId]: { ...attempt, secondsLeft: attempt.secondsLeft - 1 },
        };
    }
    submitAttempt(assessmentId) {
        const attempt = this.attempts[assessmentId];
        if (!attempt)
            return undefined;
        const items = this.getQuestionsByAssessment(assessmentId);
        let totalPoints = 0;
        let earnedPoints = 0;
        for (const { question } of items) {
            totalPoints += question.weight;
            const keyIds = question.choices.filter((c) => c.isKey).map((c) => c.id).sort();
            const selectedIds = [...(attempt.answers[question.id] ?? [])].sort();
            const isCorrect = keyIds.length > 0 &&
                keyIds.length === selectedIds.length &&
                keyIds.every((id, i) => id === selectedIds[i]);
            if (isCorrect) {
                earnedPoints += question.weight;
            }
        }
        const scorePercent = totalPoints > 0 ? Math.round((earnedPoints / totalPoints) * 100) : 0;
        const submitted = {
            ...attempt,
            status: 'submitted',
            submittedAt: new Date().toISOString(),
            earnedPoints,
            totalPoints,
            scorePercent,
        };
        this.attempts = { ...this.attempts, [assessmentId]: submitted };
        this.persist();
        return submitted;
    }
    resetAttempt(assessmentId) {
        const next = { ...this.attempts };
        delete next[assessmentId];
        this.attempts = next;
        this.persist();
    }
}
export const appStore = new AssessmentStore();
