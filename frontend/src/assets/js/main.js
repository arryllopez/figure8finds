const stickyClasses = ["fixed"];
const unstickyClasses = [];
const stickyClassesContainer = [
	"bg-[#FAF8F2]/90",
	"dark:bg-[#161916]/90",
	"backdrop-blur-md",
	"shadow-md",
	"rounded-2xl",
	"border-[#E6E2D9]/80",
	"dark:border-neutral-700/60",
];
const unstickyClassesContainer = ["border-transparent", "rounded-none"];

function getHeader() {
	return document.getElementById("header");
}

window.evaluateHeaderPosition = () => {
	const headerElement = getHeader();
	if (!headerElement || !headerElement.firstElementChild) return;
	const container = headerElement.firstElementChild;
	if (window.scrollY > 48) {
		container.classList.add(...stickyClassesContainer);
		container.classList.remove(...unstickyClassesContainer);
	} else {
		container.classList.remove(...stickyClassesContainer);
		container.classList.add(...unstickyClassesContainer);
	}
};

window.stickyHeaderFuncionality = () => {
	window.addEventListener("scroll", evaluateHeaderPosition, { passive: true });
	evaluateHeaderPosition();
};

window.applyMenuItemClasses = () => {
	const menuItems = document.querySelectorAll("#menu a[href]");
	menuItems.forEach((item) => {
		if (item.pathname === window.location.pathname) {
			item.classList.add("text-[#204B39]", "dark:text-white");
		}
	});
};

window.openMobileMenu = () => {
	document.getElementById("openMenu")?.classList.add("hidden");
	const closeMenu = document.getElementById("closeMenu");
	closeMenu?.classList.remove("hidden");
	closeMenu?.classList.add("flex");
	document.getElementById("menu")?.classList.remove("hidden");
	const bg = document.getElementById("mobileMenuBackground");
	if (bg) {
		bg.classList.add("opacity-0");
		bg.classList.remove("hidden");
		setTimeout(() => bg.classList.remove("opacity-0"), 1);
	}
};

window.closeMobileMenu = () => {
	const closeMenu = document.getElementById("closeMenu");
	closeMenu?.classList.add("hidden");
	closeMenu?.classList.remove("flex");
	document.getElementById("openMenu")?.classList.remove("hidden");
	document.getElementById("menu")?.classList.add("hidden");
	document.getElementById("mobileMenuBackground")?.classList.add("hidden");
};

function mobileMenuFunctionality() {
	document.getElementById("openMenu")?.addEventListener("click", openMobileMenu);
	document.getElementById("closeMenu")?.addEventListener("click", closeMobileMenu);
}

document.addEventListener("DOMContentLoaded", () => {
	stickyHeaderFuncionality();
	applyMenuItemClasses();
	mobileMenuFunctionality();
});
