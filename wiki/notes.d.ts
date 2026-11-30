// Note type declarations for the Corral Server Core stereoscopic wiki (Specreon native layout, one wiki over the Go module under server/).
// Notes are plain data checked by tsc. Every edge comes from an ES import, never from a string:
//   an L2 imports the unit scripts that guard it   -> `guards`  (l2 > test)
//   an E2E imports the code functions it drives     -> `drives`  (e2e > code)
//   an E2E imports its scenario script whole        -> `runs`    (e2e > play)
//   the engine reads each Go test's own calls       -> `binds`   (test > code)
// The code root is declared once, on `tree.roots` in config/project.toml; `wiki mirror` writes the stubs under wiki/.tree/ that
// let tsc see project files, so `import t0 from '@repo/server/internal/discovery/dead_pane_test.go'` is a real compiler dependency.
// Witnesses the native graph cannot hold are stated in the note's prose, with the reason, and never as a path string in a field.

type Bilingual = { readonly en: string; readonly zh: string };
type SemanticStatus = 'requirement' | 'guideline' | 'tentative';
type ReviewPolicy = 'agent自治';
type FoldedRef = `folded/${string}.md`;

/** A code function, imported by name from its mirror stub: `import { run } from '@repo/server/cmd/agentmirrord/main.go'`. */
type Code = { readonly id: string };
/** A Go unit script (`*_test.go` beside the code), imported whole from its mirror stub. */
type UnitScript = { readonly file: string };
/** A scenario script under an `e2e/` folder, imported whole from its mirror stub. */
type ScenarioScript = { readonly file: `e2e/${string}` | `${string}/e2e/${string}` };
/** A span of lines of a raw source under wiki/sources/: the person's own words, cited, never paraphrased into the note. */
type SourceSpan = { readonly file: `wiki/sources/${string}.md`; readonly lines: readonly [number, number] };

/**
 * Vision: an overarching goal above L1, shared by the whole system and owned by no pillar (wiki/vision/).
 * Written or changed only after the user explicitly authorizes it.
 */
type Vision = {
  readonly title: Bilingual;
  readonly text: Bilingual;
  readonly sources?: readonly SourceSpan[];
};

/** L1: a capability promise in plain language, naming the Vision(s) it realises. */
type L1 = {
  readonly semanticStatus: SemanticStatus;
  readonly review?: ReviewPolicy;
  readonly folded?: FoldedRef;
  readonly title: Bilingual;
  readonly text: Bilingual;
  readonly sources?: readonly SourceSpan[];
};

/** L2: a behavioural contract (trigger/input, states/branches, boundary rules, expected output/refusal). It names its unit scripts and no code, and cites no source. */
type L2 = {
  readonly semanticStatus: SemanticStatus;
  readonly review?: ReviewPolicy;
  readonly folded?: FoldedRef;
  readonly title: Bilingual;
  readonly text: Bilingual;
  /** The unit scripts that guard this contract, each an import. A contract without one is a ring gap. */
  readonly scripts?: readonly UnitScript[];
};

/** Scenario (E2E): a user journey with observable steps. It names the code it drives and, where one exists, its scenario script. */
type Scenario = {
  readonly semanticStatus?: SemanticStatus;
  readonly title: Bilingual;
  readonly text?: Bilingual;
  readonly steps: readonly Bilingual[];
  readonly script?: ScenarioScript | readonly ScenarioScript[];
  /** The code functions this scenario drives, each an import. */
  readonly drives?: readonly Code[];
  readonly sources?: readonly SourceSpan[];
};
