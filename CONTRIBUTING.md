# Contributing

- It should be possible to diagnose a test's failure without reading the test's source. See [Useful test failures](https://google.github.io/styleguide/go/decisions#useful-test-failures).
- Use the same expected value in test comparisons and failure messages to avoid duplication and drift.
- Prefer `t.Error` over `t.Fatal` when reporting mismatches. Stop the test only when further checks cannot safely or meaningfully continue. See [Keep going](https://google.github.io/styleguide/go/decisions#keep-going).
