type PublicNameIssue = "empty" | "format" | "reserved";

// A public name is a single lowercase DNS label capped by the publication UI contract.
const namePattern = /^[a-z0-9](?:[a-z0-9-]{0,30}[a-z0-9])?$/u;

const publicNameIssue = (
  value: string,
  reservedNames?: ReadonlySet<string>,
): PublicNameIssue | undefined => {
  if (value.trim() === "") {
    return "empty";
  }
  if (!namePattern.test(value) || value !== value.trim()) {
    return "format";
  }
  if (reservedNames?.has(value) === true) {
    return "reserved";
  }
  return undefined;
};

export { publicNameIssue };
