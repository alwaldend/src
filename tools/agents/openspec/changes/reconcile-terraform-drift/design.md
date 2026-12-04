## Design

Put the deployment procedure in the existing Terraform reference. Distinguish an acceptable full plan from a plan with unexpected or broken actions. Reconcile such actions explicitly before applying them. For a necessary partial apply, state why it is needed and what remains, then rerun the full plan. Deployment authority and interactive review requirements still apply.
