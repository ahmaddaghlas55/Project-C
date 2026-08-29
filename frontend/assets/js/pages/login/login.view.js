export function createLoginView() {
  const form = document.querySelector('[data-login-form]');
  const emailInput = document.querySelector('#email');
  const passwordInput = document.querySelector('#password');
  const status = document.querySelector('[data-login-status]');
  const submitBtn = document.querySelector('[data-login-submit]');

  if (!form || !emailInput || !passwordInput || !status || !submitBtn) {
    return null;
  }

  return {
    form,
    emailInput,
    passwordInput,
    status,
    submitBtn,
    setLoading(isLoading) {
      submitBtn.disabled = isLoading;
      submitBtn.textContent = isLoading ? 'Signing in…' : 'Log in';
      submitBtn.setAttribute('aria-busy', String(isLoading));
    },
    setError(message) {
      status.textContent = message || '';
      status.classList.remove('success');
      status.classList.add('error');
    },
    setSuccess(message) {
      status.textContent = message || '';
      status.classList.remove('error');
      status.classList.add('success');
    },
    clearStatus() {
      status.textContent = '';
      status.classList.remove('error', 'success');
    },
  };
}
