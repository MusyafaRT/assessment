export type UserRole = 'answerer' | 'maker';

export type ScreenId =
  | 'login'
  | 'answerer-home'
  | 'worksheet'
  | 'courses'
  | 'assessments'
  | 'assessment-detail'
  | 'questions'
  | 'question-detail'
  | 'rag-documents';

export interface SessionUser {
  id?: string;
  name: string;
  email: string;
  role: UserRole;
}

export interface CourseItem {
  id: string;
  code: string;
  name: string;
  instructor: string;
  status: 'Active' | 'Draft' | 'Archived';
  description: string;
}

export interface SectionItem {
  id: string;
  assessmentId: string;
  name: string;
  description?: string;
  topic?: string;
  targetQuestions?: number;
  weight: number;
  order: number;
}

export interface AssessmentItem {
  id: string;
  courseId: string;
  title: string;
  description: string;
  instructions?: string;
  status: 'Published' | 'Draft';
  durationMinutes: number;
  passingScore: number;
  maxAttempts?: number;
  version?: number;
  openAt: string;
  closeAt: string;
}

export interface ChoiceItem {
  id: string;
  text: string;
  isKey: boolean;
  position?: number;
}

export interface QuestionItem {
  id: string;
  sectionId: string;
  text: string;
  weight: number;
  type: 'single' | 'multiple';
  backendType?: string;
  explanation: string;
  position?: number;
  choices: ChoiceItem[];
}

export interface AttemptItem {
  id?: string;
  assessmentId: string;
  assessmentTitle?: string;
  attemptNumber?: number;
  answers: Record<string, string[]>;
  textAnswers?: Record<string, string>;
  flagged: Record<string, boolean>;
  secondsLeft: number;
  status: 'in_progress' | 'submitted';
  submittedAt?: string;
  scorePercent?: number;
  earnedPoints?: number;
  totalPoints?: number;
  passed?: boolean;
}

export const formatNumber = (value: number): string =>
  new Intl.NumberFormat('en-US').format(value);
