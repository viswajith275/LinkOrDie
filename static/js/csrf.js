(() => {
	const token = () => document.cookie.split("; ")
		.find((cookie) => cookie.startsWith("csrf_token="))
		?.slice("csrf_token=".length) ?? "";

	const addTokens = (root = document) => {
		const value = token();
		root.querySelectorAll('form[method="post"], form[method="put"], form[method="delete"]').forEach((form) => {
			let field = form.querySelector('input[name="_csrf"]');
			if (!field) {
				field = document.createElement("input");
				field.type = "hidden";
				field.name = "_csrf";
				form.appendChild(field);
			}
			field.value = value;
		});
	};

	document.addEventListener("DOMContentLoaded", () => addTokens());
	document.addEventListener("htmx:afterSwap", (event) => addTokens(event.detail.target));
	document.addEventListener("htmx:configRequest", (event) => {
		event.detail.headers["X-CSRF-Token"] = token();
	});
})();
