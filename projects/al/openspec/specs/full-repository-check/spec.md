# full-repository-check Specification

## Purpose

Private checkpoints let the repository checker reuse completed phases only
when the source candidate and validated plan match.

## Requirements

### Requirement: Resume an interrupted repository check

The checker SHALL persist an atomic private checkpoint before phases begin and after each completed phase. Resume SHALL reuse only completed phases for the same verified source candidate and validated plan.

#### Scenario: An interrupted check continues

- **WHEN** a process exits between phases and a fresh checker resumes its checkpoint on the same clean Git candidate
- **THEN** completed phase results remain available and pending phases execute

#### Scenario: A source change preserves the target count

- **WHEN** an edit, untracked source, or different commit changes the checkout after the checkpoint
- **THEN** the checker rejects reuse before executing phases
