// The words drawn onto a board by its pieces and starting templates, in the language of whoever places them.
import type { TranslationFunctions } from '../../i18n/i18n-types';
import type { StarterWords } from './sketchStarters';

export const sketchWords = (LL: TranslationFunctions): StarterWords => ({
  title: LL.sketchCardTitle(),
  heading: LL.sketchWordHeading(),
  text: LL.sketchCardText(),
  button: LL.sketchCardButton(),
  label: LL.sketchWordLabel(),
  hint: LL.sketchWordHint(),
  option: LL.sketchWordOption(),
  item: LL.sketchWordItem(),
  name: LL.sketchWordName(),
  email: LL.sketchWordEmail(),
  column: LL.sketchWordColumn(),
  link: LL.sketchLink(),
  submit: LL.sketchWordSubmit(),
  cancel: LL.cancel(),
  image: LL.sketchWordImage(),
  start: LL.sketchWordStart(),
  step: LL.sketchWordStep(),
  decision: LL.sketchWordDecision(),
  end: LL.sketchWordEnd(),
  idea: LL.sketchWordIdea(),
  topic: LL.sketchWordTopic(),
  todo: LL.sketchWordTodo(),
  doing: LL.sketchWordDoing(),
  done: LL.sketchWordDone(),
});
