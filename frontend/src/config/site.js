// Get site URL from environment variable, use default value if not set
const SITE_URL = import.meta.env.PUBLIC_SITE_URL || 'https://figure8finds.ca';

export const siteConfig = {
	title: "Figure 8 Finds",
	author: "Figure 8 Finds",
	url: SITE_URL,
	mail: "hello@figure8finds.ca",
	meta: {
		title: "Figure 8 Finds — Compare Fishing Gear Prices Across Canada",
		description:
			"Compare fishing gear prices from Canadian retailers and local tackle shops. Find the gear you want, compare total costs, and spend more time fishing.",
		keywords:
			"fishing gear prices Canada, compare fishing tackle, Canadian fishing retailers, fishing rods reels lures, local tackle shops",
		image: `${SITE_URL}/og.jpg`,
	},
	social: {
		twitter: "",
		github: "",
	},
};

export const socialLinks = [];
