import { loginUser } from './login.model.js';
import { createLoginView } from './login.view.js';

const view = createLoginView();

if (view) {
  view.form.addEventListener('submit', async (event) => {
    event.preventDefault();

    const email = view.emailInput.value;
    const password = view.passwordInput.value;

    view.clearStatus();
    view.setLoading(true);

    try {
      await loginUser(email, password);
      view.setSuccess('Signed in successfully.');
      view.form.reset();
    } catch (error) {
      view.setError(error.message || 'Login failed.');
    } finally {
      view.setLoading(false);
    }
  });
}
