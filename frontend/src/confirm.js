export function confirmAction(dialog, options) {
  const {
    title,
    content,
    positiveText,
    negativeText,
    type = 'warning',
  } = options;

  return new Promise((resolve) => {
    let settled = false;
    const finish = (value) => {
      if (settled) return;
      settled = true;
      resolve(value);
    };

    dialog[type]({
      title,
      content,
      positiveText,
      negativeText,
      maskClosable: false,
      closeOnEsc: true,
      onPositiveClick: () => finish(true),
      onNegativeClick: () => finish(false),
      onClose: () => finish(false),
    });
  });
}
