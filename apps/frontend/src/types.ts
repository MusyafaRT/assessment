export type UserRole = 'answerer' | 'maker';

export type ScreenId =
  | 'login'
  | 'answerer-home'
  | 'worksheet'
  | 'courses'
  | 'assessments'
  | 'assessment-detail'
  | 'questions'
  | 'question-detail';

export interface SessionUser {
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
  weight: number;
  order: number;
}

export interface AssessmentItem {
  id: string;
  courseId: string;
  title: string;
  description: string;
  status: 'Published' | 'Draft';
  durationMinutes: number;
  passingScore: number;
  openAt: string;
  closeAt: string;
}

export interface ChoiceItem {
  id: string;
  text: string;
  isKey: boolean;
}

export interface QuestionItem {
  id: string;
  sectionId: string;
  text: string;
  weight: number;
  type: 'single' | 'multiple';
  explanation: string;
  choices: ChoiceItem[];
}

export interface AttemptItem {
  assessmentId: string;
  answers: Record<string, string[]>;
  flagged: Record<string, boolean>;
  secondsLeft: number;
  status: 'in_progress' | 'submitted';
  submittedAt?: string;
  scorePercent?: number;
  earnedPoints?: number;
  totalPoints?: number;
}

export const formatNumber = (value: number): string =>
  new Intl.NumberFormat('en-US').format(value);
