type StorageArea = "localStorage" | "sessionStorage";

const readStoredValue = (area: StorageArea, key: string): string | undefined => {
  try {
    return globalThis[area].getItem(key) ?? undefined;
  } catch {
    return undefined;
  }
};

const storeValue = (area: StorageArea, key: string, value?: string): "saved" | "unavailable" => {
  try {
    if (value === undefined) {
      globalThis[area].removeItem(key);
    } else {
      globalThis[area].setItem(key, value);
    }
    return "saved";
  } catch {
    return "unavailable";
  }
};

export { readStoredValue, storeValue };
