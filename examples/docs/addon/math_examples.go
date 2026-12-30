package addon

func mathInline() IsComponent {
	return StyledText(
		Text("Euler's identity, "),
		MathFormula(`e^{i\pi} + 1 = 0`),
		Text(", links five fundamental constants; the hypotenuse of a right triangle is "),
		MathFormula(`c = \sqrt{a^2 + b^2}`),
		Text("."),
	)
}

func mathEquations() IsComponent {
	return VStack(
		MathEquation(`\int_{-\infty}^{\infty} e^{-x^2}\,dx = \sqrt{\pi}`),
		MathEquation(`\sum_{n=1}^{\infty} \frac{1}{n^2} = \frac{\pi^2}{6}`),
		MathEquation(`f(x) = \frac{1}{\sigma\sqrt{2\pi}} \exp\left(-\frac{(x-\mu)^2}{2\sigma^2}\right)`),
	)
}

func mathMatrix() IsComponent {
	return VStack(
		MathEquation(`R(\theta) = \begin{pmatrix} \cos\theta & -\sin\theta \\ \sin\theta & \cos\theta \end{pmatrix}`),
		MathEquation(`\begin{aligned} \nabla \cdot \mathbf{E} &= \frac{\rho}{\varepsilon_0} \\ \nabla \cdot \mathbf{B} &= 0 \end{aligned}`),
	)
}

func mathLabelled() IsComponent {
	return MathEquation(`E = mc^2`).Label("Energy equals mass times the speed of light squared")
}
