// 未保存の設問と選択肢には負のIDを割り当てる。同じミリ秒内の複製でも重複させない。
let lastId = 0;
export const createId = () => {
  lastId = Math.min(-Date.now(), lastId - 1);
  return lastId;
};

export const createStringId = () => `${Math.random().toString(36).substring(2, 15)}-${Date.now()}`;
