export interface Question {
  id: string;
  soru: string;
  a: string;
  b: string;
  c: string;
  d: string;
  e: string;
  dogrucevap: string;
  ders: string;
  konu: string;
  kaynak: 'cikmis' | 'generated';
}

export interface Topic {
  ders: string;
  konu: string;
  cikmis: number;
  generated: number;
}

export interface Distribution {
  ders: string;
  konu: string;
  adet: number;
}

// Admin panel (backend) tarafından oluşturulan test.
export interface Test {
  id: string;
  isim: string;
  type: 'quiz' | 'deneme';
  ders: string;            // quiz: konu dersi; deneme: 'genel'
  konu?: string;           // quiz için (omitempty)
  question_ids: string[];
  duration_min: number;
  published: boolean;
}