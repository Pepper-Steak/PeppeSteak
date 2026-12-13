import type { ReactElement } from "react";
import { IntroductionPresentational } from "./IntroductionPresentational.tsx";

const IntroductionContainer = (): ReactElement => <IntroductionPresentational loginTo="/login" />;

export { IntroductionContainer };
