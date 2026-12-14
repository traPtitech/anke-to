export const insertToArray = <T>(array: T[], index: number, item: T) => {
  return [...array.slice(0, index), item, ...array.slice(index)];
};

export const removeFromArray = <T>(array: T[], index: number) => {
  return [...array.slice(0, index), ...array.slice(index + 1)];
};

export const replaceInArray = <T>(array: T[], index: number, item: T) => {
  return [...array.slice(0, index), item, ...array.slice(index + 1)];
};

export const moveInArray = <T>(array: T[], from: number | null, to: number | null) => {
  if (from === null || to === null || from === to || from < 0 || from >= array.length || to < 0 || to >= array.length) {
    return array;
  }
  const item = array[from];
  const newArray = removeFromArray(array, from);
  return insertToArray(newArray, to, item);
};

export const excludeFalsy = <T>(array: (T | null | undefined)[]): T[] => {
  return array.filter((item): item is T => !!item);
};
