const listKey = ["lending", "admin-lendings"] as const;
const detailKey = (id: string): readonly string[] => [...listKey, id];
const instancesKey = (id: string): readonly string[] => [...detailKey(id), "instances"];

export { detailKey, instancesKey, listKey };
