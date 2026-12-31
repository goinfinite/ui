function resolveExecutableTemplateScriptType(scriptElement) {
  if (!scriptElement.hasAttribute("data-ui-template-script")) {
    return null;
  }
  if (scriptElement.hasAttribute("src")) {
    return null;
  }
  const scriptType = (scriptElement.getAttribute("type") ?? "")
    .trim()
    .toLowerCase();
  if (
    scriptType === "" ||
    scriptType === "text/javascript" ||
    scriptType === "module"
  ) {
    return scriptType;
  }
  return null;
}

function runTemplateScriptClone(executableScript, scriptType) {
  if (scriptType === "module") {
    executableScript.addEventListener("load", () => executableScript.remove(), {
      once: true,
    });
    executableScript.addEventListener(
      "error",
      () => executableScript.remove(),
      { once: true },
    );
    document.head.append(executableScript);
    setTimeout(() => executableScript.remove(), 0);
    return;
  }
  document.head.append(executableScript);
  executableScript.remove();
}

function executeTemplateScripts(templateElement) {
  if (templateElement.dataset.uiToolsetTemplateScriptsExecuted === "true") {
    return;
  }
  templateElement.dataset.uiToolsetTemplateScriptsExecuted = "true";
  const scriptElements = templateElement.content.querySelectorAll("script");
  for (const scriptElement of scriptElements) {
    const scriptType = resolveExecutableTemplateScriptType(scriptElement);
    if (scriptType === null) {
      continue;
    }
    const executableScript = document.createElement("script");
    for (const attribute of scriptElement.attributes) {
      executableScript.setAttribute(attribute.name, attribute.value);
    }
    executableScript.textContent = scriptElement.textContent;
    runTemplateScriptClone(executableScript, scriptType);
    scriptElement.remove();
  }
  const nestedTemplateElements =
    templateElement.content.querySelectorAll("template");
  for (const nestedTemplateElement of nestedTemplateElements) {
    executeTemplateScripts(nestedTemplateElement);
  }
}

function executeTemplateScriptsInNode(rootNode) {
  if (!(rootNode instanceof Node)) {
    return;
  }
  if (rootNode instanceof HTMLTemplateElement) {
    executeTemplateScripts(rootNode);
  }
  if (
    !(
      rootNode instanceof Document ||
      rootNode instanceof Element ||
      rootNode instanceof DocumentFragment
    )
  ) {
    return;
  }
  const templateElements = rootNode.querySelectorAll("template");
  for (const templateElement of templateElements) {
    executeTemplateScripts(templateElement);
  }
}

function executeSwappedTemplateScripts() {
  const addedClassName = window.htmx?.config?.addedClass ?? "htmx-added";
  const addedElements = Array.from(
    document.getElementsByClassName(addedClassName),
  );
  for (const addedElement of addedElements) {
    if (addedElement.isConnected) {
      executeTemplateScriptsInNode(addedElement);
    }
  }
}

document.addEventListener("htmx:afterSwap", executeSwappedTemplateScripts);
