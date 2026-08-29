export async function loginUser(email, password) {
  await new Promise((resolve) => setTimeout(resolve, 500));

  const trimmedEmail = String(email || '').trim();
  const trimmedPassword = String(password || '').trim();

  if (!trimmedEmail || !trimmedPassword) {
    throw new Error('Please enter both email and password.');
  }

  if (!/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(trimmedEmail)) {
    throw new Error('Please enter a valid email address.');
  }

  return {
    ok: true,
    token: 'demo-token',
    user: {
      email: trimmedEmail,
    },
  };
}
