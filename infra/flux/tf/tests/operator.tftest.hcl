# Run the local renderer, but never send Kubernetes requests.
provider "kustomization" {
  alias                = "offline"
  kubeconfig_incluster = false
}

override_resource {
  target = kustomization_resource.prerequisites
}

override_resource {
  target = kustomization_resource.operator
}

override_resource {
  target = kustomization_resource.instance
}

run "bootstrap_operator" {
  command = plan

  providers = {
    kustomization = kustomization.offline
  }

  variables {
    kubernetes_ca    = "unused"
    kubernetes_token = "unused"
  }

  assert {
    condition = (
      local.endpoint == "https://flux.alwaldend.com:6443" &&
      toset([for obj in kustomization_resource.prerequisites : jsondecode(obj.manifest).metadata.name]) == toset([
        "flux-system",
        "fluxinstances.fluxcd.controlplane.io",
        "fluxreports.fluxcd.controlplane.io",
        "resourcesets.fluxcd.controlplane.io",
        "resourcesetinputproviders.fluxcd.controlplane.io",
      ])
    )
    error_message = "Bootstrap the Flux namespace and operator CRDs on the Flux cluster first."
  }

  assert {
    condition = one([
      for ns in [for obj in kustomization_resource.prerequisites : jsondecode(obj.manifest)] : (
        try(ns.metadata.annotations["fluxcd.controlplane.io/prune"], "") == "disabled" &&
        try(ns.metadata.annotations["kustomize.toolkit.fluxcd.io/prune"], "") == "Disabled" &&
        try(ns.metadata.annotations["kustomize.toolkit.fluxcd.io/ssa"], "") == "Ignore" &&
        try(ns.metadata.labels["pod-security.kubernetes.io/warn"], "") == "restricted" &&
        try(ns.metadata.labels["pod-security.kubernetes.io/warn-version"], "") == "latest"
      ) if ns.kind == "Namespace" && ns.metadata.name == "flux-system"
    ])
    error_message = "Bootstrap must protect flux-system from pruning and retain its Pod Security warnings."
  }

  assert {
    condition = [
      for binding in [for obj in kustomization_resource.operator : jsondecode(obj.manifest)] : (
        binding.kind == "ClusterRoleBinding" &&
        binding.roleRef.apiGroup == "rbac.authorization.k8s.io" &&
        binding.roleRef.kind == "ClusterRole" &&
        binding.roleRef.name == "system:service-account-issuer-discovery" &&
        binding.subjects == [{
          apiGroup = "rbac.authorization.k8s.io"
          kind     = "User"
          name     = "system:anonymous"
        }]
        ) if anytrue([for subject in try(binding.subjects, []) :
          contains(["system:anonymous", "system:unauthenticated"], subject.name)
      ])
    ] == [true]
    error_message = "Anonymous clients must receive only the built-in service account issuer discovery role."
  }

  assert {
    condition = (
      length(kustomization_resource.prerequisites) == 5 &&
      length(kustomization_resource.operator) == 10 &&
      setunion(
        toset(keys(kustomization_resource.prerequisites)),
        toset(keys(kustomization_resource.operator)),
        toset(keys(kustomization_resource.instance)),
      ) == data.kustomization_build.bootstrap.ids &&
      toset([for obj in kustomization_resource.operator : jsondecode(obj.manifest).kind]) == toset([
        "ServiceAccount", "ClusterRole", "ClusterRoleBinding", "Service", "Deployment", "ConfigMap",
      ])
    )
    error_message = "Apply the whole bootstrap in three stages with the CA alongside the operator."
  }

  assert {
    condition = one([
      for obj in kustomization_resource.operator : (
        obj.wait && jsondecode(obj.manifest).metadata.namespace == "flux-system" &&
        startswith(jsondecode(obj.manifest).spec.template.spec.containers[0].image, "forgejo.alwaldend.com/alwaldend/flux-operator@sha256:")
      ) if jsondecode(obj.manifest).kind == "Deployment"
    ])
    error_message = "Wait for the operator Deployment using the pinned Forgejo image."
  }

  assert {
    condition = one([
      for template in [
        for obj in kustomization_resource.operator : jsondecode(obj.manifest).spec.template
        if jsondecode(obj.manifest).kind == "Deployment"
        ] : (
        template.metadata.labels["alwaldend.com/web-config"] == "flux-operator-web" &&
        contains(template.spec.containers[0].args, "--web-config-secret-name=flux-operator-web") &&
        alltrue([for volume in template.spec.volumes : !can(volume.secret)]) &&
        one([for volume in template.spec.volumes : volume.configMap.name if volume.name == "server-ca"]) == "alwaldend-server-ca" &&
        one([for env in template.spec.containers[0].env : env.value if env.name == "SSL_CERT_DIR"]) == "/etc/ssl/certs:/etc/flux/server-ca" &&
        one([for mount in template.spec.containers[0].volumeMounts :
          mount.readOnly && mount.mountPath == "/etc/flux/server-ca" if mount.name == "server-ca"
        ])
      )
    ])
    error_message = "Route only to pods that watch the web Secret and trust Vault without requiring credentials at bootstrap."
  }

  assert {
    condition     = toset(keys(kustomization_resource.instance)) == toset(["fluxcd.controlplane.io/FluxInstance/flux-system/flux"])
    error_message = "Only the FluxInstance belongs in the final bootstrap stage."
  }

  assert {
    condition = one([
      for cm in [for obj in kustomization_resource.operator : jsondecode(obj.manifest)] :
      cm.metadata.namespace == "flux-system" && cm.metadata.name == "alwaldend-server-ca" && cm.data == {
        "ca.crt" = file("../../../data/ssl/alwaldend.com/pki_ca_servers.crt")
      } if cm.kind == "ConfigMap"
    ])
    error_message = "The generated ConfigMap must match the public server CA."
  }

  assert {
    condition = one([
      for instance in [for obj in kustomization_resource.instance : jsondecode(obj.manifest)] : (
        instance.apiVersion == "fluxcd.controlplane.io/v1" && instance.metadata.name == "flux" &&
        instance.spec.distribution.registry == "forgejo.alwaldend.com/alwaldend" &&
        instance.spec.distribution.variant == "upstream-alpine" &&
        !can(instance.spec.distribution.artifact) &&
        toset(instance.spec.components) == toset(["source-controller", "kustomize-controller"]) &&
        one([for image in jsondecode(file("../../images/defs/flux/images.json")).images :
          image.tag if basename(image.repository) == "flux-cli"
        ]) == "v${instance.spec.distribution.version}" &&
        length(setsubtract(instance.spec.components, [
          for image in jsondecode(file("../../images/defs/flux/images.json")).images : basename(image.repository)
        ])) == 0
      ) if instance.kind == "FluxInstance"
    ])
    error_message = "Select the embedded release and the Git and Kustomize controllers from the mirrored inventory."
  }

  assert {
    condition = one([
      for sync in [for obj in kustomization_resource.instance : jsondecode(obj.manifest).spec.sync if jsondecode(obj.manifest).kind == "FluxInstance"] :
      sync.kind == "GitRepository" && sync.url == "https://forgejo.alwaldend.com/alwaldend/src.git" &&
      sync.ref == "refs/heads/master" && sync.path == "./infra/flux/sync" && !can(sync.pullSecret) &&
      yamldecode(file("../../../${sync.path}/kustomization.yaml")).kind == "Kustomization"
    ])
    error_message = "Sync the platform Kustomization anonymously from the master branch on Forgejo."
  }

  assert {
    condition = one([
      for patch in jsondecode(kustomization_resource.instance["fluxcd.controlplane.io/FluxInstance/flux-system/flux"].manifest).spec.kustomize.patches :
      anytrue([for op in yamldecode(patch.patch) :
        op.op == "add" && op.path == "/spec/template/spec/containers/0/args/-" && op.value == "--no-remote-bases=true"
      ]) if patch.target.kind == "Deployment" && patch.target.name == "kustomize-controller"
    ])
    error_message = "Reject remote Kustomize resources during reconciliation."
  }

  assert {
    condition = one([
      for pod in [
        for patch in jsondecode(kustomization_resource.instance["fluxcd.controlplane.io/FluxInstance/flux-system/flux"].manifest).spec.kustomize.patches :
        yamldecode(patch.patch).spec.template.spec if patch.target.name == "source-controller"
        ] : (
        pod.volumes[0].configMap.name == "alwaldend-server-ca" &&
        pod.containers[0].volumeMounts[0].name == pod.volumes[0].name &&
        pod.containers[0].volumeMounts[0].readOnly &&
        pod.containers[0].env[0].name == "SSL_CERT_DIR" &&
        pod.containers[0].env[0].value == "/etc/ssl/certs:${pod.containers[0].volumeMounts[0].mountPath}"
      )
    ])
    error_message = "Mount the CA read-only in source-controller and retain system trust."
  }
}
