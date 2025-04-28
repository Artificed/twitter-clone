<script lang="ts">
	let currentStep = $state(1);

	let name = $state('');
	let username = $state('');
	let email = $state('');
	let password = $state('');
	let confirmPassword = $state('');
	let gender = $state('');
	let profilePicture = $state<File | null>(null);
	let banner = $state<File | null>(null);
	let dob = $state('');
	let securityQuestion = $state('');
	let securityAnswer = $state('');
	let subscribeNewsletter = $state(false);
	let profilePicturePreview = $state<string | null>(null);
	let bannerPreview = $state<string | null>(null);

	let verificationCode = $state('');

	let errors = $state<Record<string, string>>({});
	let formError = $state<string | null>(null);
	let isLoading = $state(false);
	let verificationSent = $state(false);
	let resendCooldown = $state(0);
	let resendTimerInterval: ReturnType<typeof setInterval> | null = null;

	const securityQuestions = [
		'What was the name of your first pet?',
		'What city were you born in?',
		'What is your favorite video game?',
		'What was the name of your first school?',
		'What was your childhood nickname?'
	];

	const isStep1Valid = $derived(() => {
		return (
			name &&
			username &&
			email &&
			password &&
			confirmPassword &&
			gender &&
			dob &&
			securityQuestion &&
			securityAnswer
		);
	});

	function validateStep1() {
		const newErrors: Record<string, string> = {};
		const nameRegex = /^[a-zA-Z\s]+$/;
		const emailRegex = /^[^\s@]+@[^\s@]+\.[^\s@]+$/;

		if (name.length <= 4) {
			newErrors.name = 'Name must be more than 4 characters.';
		} else if (!nameRegex.test(name)) {
			newErrors.name = 'Name cannot contain symbols or numbers.';
		}

		if (!username) {
			newErrors.username = 'Username is required.';
		}

		if (!emailRegex.test(email)) {
			newErrors.email = 'Please enter a valid email address (e.g., name@domain.com).';
		} 

		if (password.length < 8) {
			newErrors.password = 'Password must be at least 8 characters long.';
		} else {
			let passwordChecks = 0;
			if (/[A-Z]/.test(password)) passwordChecks++; 
			if (/[a-z]/.test(password)) passwordChecks++; 
			if (/[0-9]/.test(password)) passwordChecks++; 
			if (/[^A-Za-z0-9]/.test(password)) passwordChecks++;

			if (passwordChecks < 4) {
				newErrors.password =
					'Password must include uppercase, lowercase, number, and symbol.';
			}
		}

		if (password !== confirmPassword) {
			newErrors.confirmPassword = 'Passwords do not match.';
		}

		if (!gender) {
			newErrors.gender = 'Please select a gender.';
		}

		if (!dob) {
			newErrors.dob = 'Date of Birth is required.';
		} else {
			const today = new Date();
			const birthDate = new Date(dob);
			let age = today.getFullYear() - birthDate.getFullYear();
			const monthDiff = today.getMonth() - birthDate.getMonth();
			if (monthDiff < 0 || (monthDiff === 0 && today.getDate() < birthDate.getDate())) {
				age--;
			}
			if (age < 13) {
				newErrors.dob = 'You must be at least 13 years old to register.';
			}
		}

		if (!securityQuestion) {
			newErrors.securityQuestion = 'Please select a security question.';
		}
		if (!securityAnswer) {
			newErrors.securityAnswer = 'Please provide an answer to the security question.';
		}

		// Profile Picture & Banner (optional validation, e.g., file type/size)
		// if (profilePicture && profilePicture.size > MAX_SIZE) newErrors.profilePicture = 'File too large';
		// if (banner && banner.size > MAX_SIZE) newErrors.banner = 'File too large';

		errors = newErrors;
		return Object.keys(newErrors).length === 0;
	}

	function validateStep2() {
		const newErrors: Record<string, string> = {};
		if (!verificationCode || verificationCode.length !== 6 || !/^\d+$/.test(verificationCode)) {
			// Assuming a 6-digit code
			newErrors.verificationCode = 'Please enter a valid 6-digit verification code.';
		}
		errors = newErrors;
		return Object.keys(newErrors).length === 0;
	}

	// --- Event Handlers ---
	async function handleStep1Submit(event: SubmitEvent) {
		event.preventDefault(); // Manually prevent default
		formError = null;
		if (!validateStep1()) {
			return;
		}

		isLoading = true;
		try {
			// --- Placeholder for API Call (Step 1) ---
			// const formData = new FormData();
			// formData.append('name', name);
			// formData.append('username', username);
			// formData.append('email', email);
			// formData.append('password', password);
			// formData.append('gender', gender);
			// formData.append('dob', dob);
			// formData.append('securityQuestion', securityQuestion);
			// formData.append('securityAnswer', securityAnswer);
			// formData.append('subscribeNewsletter', String(subscribeNewsletter));
			// if (profilePicture) formData.append('profilePicture', profilePicture);
			// if (banner) formData.append('banner', banner);
			// TODO: Add reCAPTCHA token to formData

			console.log('Submitting Step 1 Data:', {
				name,
				username,
				email,
				/* password excluded for logging */ gender,
				dob,
				securityQuestion,
				securityAnswer,
				subscribeNewsletter,
				profilePicture: profilePicture?.name,
				banner: banner?.name
			});
			// Replace with actual API call:
			// await api.auth.registerStep1(formData);

			// Simulate API call success
			await new Promise((resolve) => setTimeout(resolve, 1500));

			// --- Placeholder: Assume API sends verification code ---
			console.log('Verification code requested for:', email);
			verificationSent = true;
			startResendCooldown();
			currentStep = 2; // Move to Step 2
			errors = {}; // Clear previous errors
			// --- End Placeholder ---
		} catch (error: any) {
			console.error('Registration Step 1 Error:', error);
			// Handle specific errors from API (e.g., username/email taken)
			if (error.response?.data?.message) {
				formError = error.response.data.message;
				// Potentially map specific API errors to field errors
				// if (error.response.data.field === 'username') errors.username = 'Username already taken.';
				// if (error.response.data.field === 'email') errors.email = 'Email already registered.';
			} else {
				formError = 'An unexpected error occurred. Please try again.';
			}
		} finally {
			isLoading = false;
		}
	}

	async function handleStep2Submit(event: SubmitEvent) {
		event.preventDefault(); // Manually prevent default
		formError = null;
		if (!validateStep2()) {
			return;
		}

		isLoading = true;
		try {
			// --- Placeholder for API Call (Step 2) ---
			console.log('Submitting Verification Code:', verificationCode, 'for email:', email);
			// Replace with actual API call:
			// await api.auth.verifyCode({ email, code: verificationCode });

			// Simulate API call success
			await new Promise((resolve) => setTimeout(resolve, 1000));

			// --- Placeholder: Assume API activates account and sends success email ---
			console.log('Account verification successful for:', email);
			alert('Registration successful! Check your email. Redirecting to login...'); // Replace with a proper toast notification
			// TODO: Replace with your client-side routing logic to redirect to the login page
			window.location.href = '/auth/login'; // Basic redirect, replace if using a router library
			// --- End Placeholder ---
		} catch (error: any) {
			console.error('Verification Error:', error);
			if (error.response?.data?.message) {
				formError = error.response.data.message; // e.g., "Invalid or expired code."
			} else {
				formError = 'Verification failed. Please check the code or request a new one.';
			}
			errors.verificationCode = 'Invalid or expired code.'; // Set field error
		} finally {
			isLoading = false;
		}
	}

	async function handleResendCode() {
		if (resendCooldown > 0) return;
		isLoading = true;
		formError = null;
		errors = {}; // Clear code error

		try {
			// --- Placeholder for Resend Code API Call ---
			console.log('Requesting resend code for:', email);
			// Replace with actual API call:
			// await api.auth.resendVerificationCode({ email });

			// Simulate API call success
			await new Promise((resolve) => setTimeout(resolve, 1000));
			console.log('New verification code sent to:', email);
			alert('A new verification code has been sent to your email.'); // Replace with toast
			startResendCooldown();
			// --- End Placeholder ---
		} catch (error: any) {
			console.error('Resend Code Error:', error);
			formError = 'Failed to resend code. Please try again later.';
		} finally {
			isLoading = false;
		}
	}

	function handleGoogleSignIn() {
		// --- Placeholder for Google Sign-In ---
		console.log('Initiating Google Sign-In...');
		// This requires integrating a Google OAuth library (e.g., gapi-script or a Svelte library)
		// 1. Initialize Google Auth client
		// 2. Trigger Google Sign-In popup/redirect
		// 3. Handle the response (get user profile info and token)
		// 4. Send the token to your backend for verification and account creation/linking
		// 5. Pre-fill form fields with Google data (name, email, profile picture)
		// 6. User might need to fill remaining fields (username, dob, gender, security q/a)
		alert(
			'Google Sign-In integration needed. This would pre-fill some fields after successful authentication.'
		);
		// Example pre-fill (replace with actual data from Google):
		// name = googleUser.name;
		// email = googleUser.email;
		// Potentially fetch profile picture URL and handle it
	}

	function handleFileChange(event: Event, type: 'profile' | 'banner') {
		const input = event.target as HTMLInputElement;
		if (input.files && input.files[0]) {
			const file = input.files[0];
			const reader = new FileReader();
			reader.onload = (e) => {
				if (type === 'profile') {
					profilePicture = file;
					profilePicturePreview = e.target?.result as string;
				} else {
					banner = file;
					bannerPreview = e.target?.result as string;
				}
			};
			reader.readAsDataURL(file);
		} else {
			// Clear if no file selected
			if (type === 'profile') {
				profilePicture = null;
				profilePicturePreview = null;
			} else {
				banner = null;
				bannerPreview = null;
			}
		}
	}

	function startResendCooldown() {
		resendCooldown = 300; // 5 minutes = 300 seconds
		if (resendTimerInterval) clearInterval(resendTimerInterval);
		resendTimerInterval = setInterval(() => {
			resendCooldown--;
			if (resendCooldown <= 0) {
				clearInterval(resendTimerInterval!);
				resendTimerInterval = null;
			}
		}, 1000);
	}

	// Cleanup timer on component destroy
	$effect(() => {
		return () => {
			if (resendTimerInterval) {
				clearInterval(resendTimerInterval);
			}
		};
	});
</script>

<div class="page register-page">
	<div class="register-container">
		{#if currentStep === 1}
			<!-- Step 1: Registration Form -->
			<form onsubmit={handleStep1Submit} novalidate>
				<h2>Create Account (Step 1 of 2)</h2>

				<button type="button" class="google-signin-btn" onclick={handleGoogleSignIn}>
					<!-- Add Google Icon SVG here -->
					Sign up with Google
				</button>
				<p class="or-divider"><span>OR</span></p>

				{#if formError}
					<p class="error-message form-error">{formError}</p>
				{/if}

				<div class="form-row">
					<div class="form-group">
						<label for="name">Full Name</label>
						<input
							type="text"
							id="name"
							bind:value={name}
							required
							aria-invalid={!!errors.name}
							aria-describedby={errors.name ? 'name-error' : undefined}
						/>
						{#if errors.name}
							<p class="error-message" id="name-error">{errors.name}</p>
						{/if}
					</div>

					<div class="form-group">
						<label for="username">Username</label>
						<input
							type="text"
							id="username"
							bind:value={username}
							required
							aria-invalid={!!errors.username}
							aria-describedby={errors.username ? 'username-error' : undefined}
						/>
						{#if errors.username}
							<p class="error-message" id="username-error">{errors.username}</p>
						{/if}
					</div>
				</div>

				<div class="form-group">
					<label for="email">Email</label>
					<input
						type="email"
						id="email"
						bind:value={email}
						required
						aria-invalid={!!errors.email}
						aria-describedby={errors.email ? 'email-error' : undefined}
					/>
					{#if errors.email}
						<p class="error-message" id="email-error">{errors.email}</p>
					{/if}
				</div>

				<div class="form-row">
					<div class="form-group">
						<label for="password">Password</label>
						<input
							type="password"
							id="password"
							bind:value={password}
							required
							aria-invalid={!!errors.password}
							aria-describedby={errors.password ? 'password-error' : undefined}
						/>
						{#if errors.password}
							<p class="error-message" id="password-error">{errors.password}</p>
						{/if}
					</div>

					<div class="form-group">
						<label for="confirmPassword">Confirm Password</label>
						<input
							type="password"
							id="confirmPassword"
							bind:value={confirmPassword}
							required
							aria-invalid={!!errors.confirmPassword}
							aria-describedby={errors.confirmPassword ? 'confirmPassword-error' : undefined}
						/>
						{#if errors.confirmPassword}
							<p class="error-message" id="confirmPassword-error">{errors.confirmPassword}</p>
						{/if}
					</div>
				</div>

				<div class="form-row">
					<fieldset class="form-group">
						<legend>Gender</legend>
						<div class="radio-group">
							<label>
								<input type="radio" name="gender" value="male" bind:group={gender} required /> Male
							</label>
							<label>
								<input type="radio" name="gender" value="female" bind:group={gender} required /> Female
							</label>
						</div>
						{#if errors.gender}
							<p class="error-message">{errors.gender}</p>
						{/if}
					</fieldset>

					<div class="form-group">
						<label for="dob">Date of Birth</label>
						<input
							type="date"
							id="dob"
							bind:value={dob}
							required
							aria-invalid={!!errors.dob}
							aria-describedby={errors.dob ? 'dob-error' : undefined}
						/>
						{#if errors.dob}
							<p class="error-message" id="dob-error">{errors.dob}</p>
						{/if}
					</div>
				</div>

				<div class="form-row">
					<div class="form-group file-input-group">
						<label for="profilePicture">Profile Picture (Optional)</label>
						<input
							type="file"
							id="profilePicture"
							accept="image/*"
							onchange={(e) => handleFileChange(e, 'profile')}
							aria-describedby={errors.profilePicture ? 'profilePicture-error' : undefined}
						/>
						{#if profilePicturePreview}
							<img src={profilePicturePreview} alt="Profile Preview" class="image-preview" />
						{/if}
						{#if errors.profilePicture}
							<p class="error-message" id="profilePicture-error">{errors.profilePicture}</p>
						{/if}
					</div>

					<div class="form-group file-input-group">
						<label for="banner">Banner Image (Optional)</label>
						<input
							type="file"
							id="banner"
							accept="image/*"
							onchange={(e) => handleFileChange(e, 'banner')}
							aria-describedby={errors.banner ? 'banner-error' : undefined}
						/>
						{#if bannerPreview}
							<img src={bannerPreview} alt="Banner Preview" class="image-preview banner-preview" />
						{/if}
						{#if errors.banner}
							<p class="error-message" id="banner-error">{errors.banner}</p>
						{/if}
					</div>
				</div>

				<div class="form-row">
					<div class="form-group">
						<label for="securityQuestion">Security Question</label>
						<select
							id="securityQuestion"
							bind:value={securityQuestion}
							required
							aria-invalid={!!errors.securityQuestion}
							aria-describedby={errors.securityQuestion ? 'securityQuestion-error' : undefined}
						>
							<option value="" disabled>Select a question...</option>
							{#each securityQuestions as question}
								<option value={question}>{question}</option>
							{/each}
						</select>
						{#if errors.securityQuestion}
							<p class="error-message" id="securityQuestion-error">{errors.securityQuestion}</p>
						{/if}
					</div>

					<div class="form-group">
						<label for="securityAnswer">Answer</label>
						<input
							type="text"
							id="securityAnswer"
							bind:value={securityAnswer}
							required
							aria-invalid={!!errors.securityAnswer}
							aria-describedby={errors.securityAnswer ? 'securityAnswer-error' : undefined}
						/>
						{#if errors.securityAnswer}
							<p class="error-message" id="securityAnswer-error">{errors.securityAnswer}</p>
						{/if}
					</div>
				</div>

				<div class="form-group checkbox-group">
					<label>
						<input type="checkbox" bind:checked={subscribeNewsletter} />
						Subscribe to newsletter
					</label>
				</div>

				<div class="form-group recaptcha-placeholder">
					<!-- Placeholder for reCAPTCHA -->
					<p>[reCAPTCHA Component Placeholder]</p>
					<!-- Add svelte-recaptcha-v2 or similar component here -->
					<!-- Remember to get site keys from Google reCAPTCHA admin -->
				</div>

				<button type="submit" class="submit-btn" disabled={isLoading}>
					{#if isLoading}
						Registering...
					{:else}
						Continue to Verification
					{/if}
				</button>

				<div class="links">
					<a href="/">Back to Landing Page</a>
					<span>Already have an account? <a href="/auth/login">Login</a></span>
				</div>
			</form>
		{:else if currentStep === 2}
			<!-- Step 2: Verification Code Input -->
			<form onsubmit={handleStep2Submit} novalidate>
				<h2>Verify Your Email (Step 2 of 2)</h2>
				<p>
					We've sent a verification code to <strong>{email}</strong>. Please enter it below. The
					code is valid for 5 minutes.
				</p>

				{#if formError}
					<p class="error-message form-error">{formError}</p>
				{/if}

				<div class="form-group">
					<label for="verificationCode">Verification Code</label>
					<input
						type="text"
						id="verificationCode"
						bind:value={verificationCode}
						required
						maxlength="6"
						inputmode="numeric"
						pattern="[0-9]*"
						autocomplete="one-time-code"
						aria-invalid={!!errors.verificationCode}
						aria-describedby={errors.verificationCode ? 'verificationCode-error' : undefined}
					/>
					{#if errors.verificationCode}
						<p class="error-message" id="verificationCode-error">{errors.verificationCode}</p>
					{/if}
				</div>

				<button type="submit" class="submit-btn" disabled={isLoading}>
					{#if isLoading}
						Verifying...
					{:else}
						Verify Account
					{/if}
				</button>

				<div class="links">
					<button
						type="button"
						class="link-button"
						onclick={handleResendCode}
						disabled={resendCooldown > 0 || isLoading}
					>
						{#if resendCooldown > 0}
							Resend Code ({Math.floor(resendCooldown / 60)}:{String(resendCooldown % 60).padStart(2, '0')})
						{:else}
							Resend Code
						{/if}
					</button>
					<button type="button" class="link-button" onclick={() => (currentStep = 1)}>
						Back to Registration Details
					</button>
				</div>
			</form>
		{/if}
	</div>
</div>

<style>
	.register-page {
		color: var(--text-color);
		font-family: sans-serif;
	}

	.register-container {
		background-color: var(--bg-color);
		border-radius: var(--rounded-border-radius);
		box-shadow: 0 4px 12px rgba(0, 0, 0, 0.1);
		width: 100%;
		max-width: 1000px;
		padding: 1.5rem 2rem;
		border: 1px solid var(--input-border-color);
		transition: background-color var(--transition-speed), border-color var(--transition-speed);
	}

	h2 {
		text-align: center;
		margin-bottom: 1rem;
		color: var(--secondary-color);
		transition: color var(--transition-speed);
	}

	.google-signin-btn {
		display: flex;
		align-items: center;
		justify-content: center;
		width: 100%;
		padding: 0.75rem;
		margin-bottom: 1rem;
		background-color: var(--white-color);
		color: var(--black-color);
		border: 1px solid var(--light-gray-color);
		border-radius: var(--rounded-border-radius);
		cursor: pointer;
		font-size: 1rem;
		transition: background-color var(--fast-transition-speed);
	}
	.google-signin-btn:hover {
		background-color: var(--light-gray-muted-color);
	}
	/* Add SVG styles for Google icon if needed */

	.or-divider {
		text-align: center;
		margin: 1rem 0;
		color: var(--gray-color);
		position: relative;
		overflow: hidden;
	}
	.or-divider span {
		background-color: var(--bg-color);
		padding: 0 10px;
		position: relative;
		z-index: 1;
		transition: background-color var(--transition-speed);
	}
	.or-divider::before,
	.or-divider::after {
		content: '';
		position: absolute;
		top: 50%;
		width: 50%;
		height: 1px;
		background-color: var(--input-border-color);
		transition: background-color var(--transition-speed);
	}
	.or-divider::before {
		left: 0;
		margin-left: -10px; /* Adjust based on span padding */
	}
	.or-divider::after {
		right: 0;
		margin-right: -10px; /* Adjust based on span padding */
	}

	.form-group {
		margin-bottom: 0.85rem;
	}

	label {
		display: block;
		margin-bottom: 0.3rem;
		font-weight: 500;
		color: var(--secondary-color);
		transition: color var(--transition-speed);
		font-size: 0.9rem;
	}

	input[type='text'],
	input[type='email'],
	input[type='password'],
	input[type='date'],
	select {
		width: 100%;
		padding: 0.5rem 0.75rem;
		border: 1px solid var(--input-border-color);
		border-radius: var(--rounded-border-radius);
		background-color: var(--bg-color);
		color: var(--text-color);
		font-size: 0.9rem;
		box-sizing: border-box;
		transition:
			border-color var(--fast-transition-speed),
			background-color var(--transition-speed),
			color var(--transition-speed);
	}

	input:focus,
	select:focus {
		outline: none;
		border-color: var(--focus-border-color);
		box-shadow: 0 0 0 2px rgba(9, 9, 11, 0.1); /* Adjust focus ring color/opacity */
	}

	input[aria-invalid='true'] {
		border-color: var(--error-color);
	}
	input[aria-invalid='true']:focus {
		box-shadow: 0 0 0 2px rgba(239, 68, 68, 0.2); /* Error focus ring */
	}

	/* Added fieldset styles */
	fieldset {
		border: none;
		padding: 0;
		margin: 0;
	}
	legend {
		padding: 0; /* Reset padding */
		margin-bottom: 0.5rem; /* Match label margin */
		font-weight: 500; /* Match label weight */
		color: var(--secondary-color);
		transition: color var(--transition-speed);
		width: 100%; /* Ensure legend takes full width if needed */
	}

	.radio-group label,
	.checkbox-group label {
		display: inline-flex; /* Changed from block */
		align-items: center;
		margin-right: 1rem; /* Spacing between radio buttons */
		font-weight: normal; /* Labels for options are usually normal weight */
		color: var(--text-color);
		cursor: pointer;
		font-size: 0.9rem; /* Match input font size */
	}
	.radio-group input[type='radio'],
	.checkbox-group input[type='checkbox'] {
		margin-right: 0.5rem;
		accent-color: var(--secondary-color); /* Style check/radio color */
		width: 1em; /* Consistent size */
		height: 1em;
	}

	.file-input-group input[type='file'] {
		padding: 0.5rem; /* Adjust padding for file input */
		border: 1px dashed var(--input-border-color);
		background-color: var(--light-gray-muted-color);
	}
	.file-input-group input[type='file']::file-selector-button {
		padding: 0.5rem 1rem;
		border: none;
		background-color: var(--secondary-color);
		color: var(--primary-color);
		border-radius: calc(var(--rounded-border-radius) / 2);
		cursor: pointer;
		margin-right: 1rem;
		transition: background-color var(--fast-transition-speed);
	}
	.file-input-group input[type='file']::file-selector-button:hover {
		opacity: 0.9;
	}

	.image-preview {
		display: block;
		max-height: 100px;
		margin-top: 0.5rem;
		object-fit: cover;
		border-radius: var(--rounded-border-radius); /* Rectangular preview for banner */
		border: 1px solid var(--input-border-color);
	}
	.banner-preview {
		max-width: 100%; /* Banner preview wider */
		max-height: 100px;
		border-radius: var(--rounded-border-radius); /* Rectangular preview for banner */
	}

	.recaptcha-placeholder {
		min-height: 78px; /* Standard reCAPTCHA v2 height */
		background-color: var(--light-gray-muted-color);
		display: flex;
		align-items: center;
		justify-content: center;
		border-radius: var(--rounded-border-radius);
		color: var(--gray-color);
		border: 1px dashed var(--input-border-color);
		margin-top: 1rem;
	}

	.submit-btn {
		width: 100%;
		padding: 0.7rem; /* Reduced button padding */
		background-color: var(--secondary-color);
		color: var(--primary-color);
		border: none;
		border-radius: var(--rounded-border-radius);
		font-size: 1rem; /* Slightly smaller button font */
		font-weight: bold;
		cursor: pointer;
		transition:
			opacity var(--fast-transition-speed),
			background-color var(--transition-speed),
			color var(--transition-speed);
		margin-top: 1rem;
	}
	.submit-btn:disabled {
		opacity: 0.6;
		cursor: not-allowed;
	}
	.submit-btn:not(:disabled):hover {
		opacity: 0.9;
	}

	.error-message {
		color: var(--error-color);
		font-size: 0.875rem;
		margin-top: 0.25rem;
	}
	.form-error {
		text-align: center;
		margin-bottom: 1rem;
		padding: 0.75rem;
		background-color: var(--toast-error-bg-color);
		border: 1px solid var(--toast-error-border-color);
		color: var(--toast-error-text-color);
		border-radius: var(--rounded-border-radius);
	}

	.links {
		margin-top: 1rem; /* Reduced margin */
		text-align: center;
		font-size: 0.9rem;
		display: flex;
		flex-direction: column; /* Stack links vertically */
		gap: 0.5rem; /* Reduced gap */
	}
	.links a,
	.links .link-button {
		color: var(--secondary-color);
		text-decoration: underline;
		background: none;
		border: none;
		padding: 0;
		font: inherit;
		cursor: pointer;
		transition: color var(--fast-transition-speed);
	}
	.links a:hover,
	.links .link-button:hover:not(:disabled) {
		opacity: 0.8;
	}
	.links .link-button:disabled {
		color: var(--gray-color);
		text-decoration: none;
		cursor: not-allowed;
	}
	.links span {
		color: var(--text-color);
	}

	/* Step 2 Specific Styles */
	#verificationCode {
		text-align: center;
		font-size: 1.5rem; /* Larger font for code */
		letter-spacing: 0.5em; /* Space out digits */
	}

	.form-row {
		display: grid;
		grid-template-columns: 1fr 1fr;
		gap: 1rem; /* Reduced gap slightly */
		margin-bottom: 0.85rem;
		align-items: start;
	}

	.form-row .form-group {
		min-width: 0;
	}

	/* Ensure elements NOT in a form-row take full width (redundant but safe) */
	form > .form-group {
		width: 100%;
	}
</style>
