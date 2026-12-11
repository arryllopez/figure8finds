export type ProductCategory =
  | "rods"
  | "reels"
  | "lures"
  | "tackle"
  | "clothing";

export type ShoppingMode = "online" | "nearby";

export interface MockOffer {
  retailer: string;
  mode: ShoppingMode;
  priceCad: number;
  location: string;
  sampleDistanceKm?: number;
  note: string;
}

export interface MockProduct {
  id: string;
  name: string;
  category: ProductCategory;
  summary: string;
  image: string;
  imageSrcSet?: string;
  imageAlt: string;
  imageRole: "product" | "illustrative";
  offers: MockOffer[];
}

export interface MockRetailer {
  name: string;
  location: string;
  description: string;
  modes: ShoppingMode[];
  categories: ProductCategory[];
}

export interface ProductCategoryInfo {
  slug: ProductCategory;
  name: string;
  description: string;
  image: string;
  imageSrcSet: string;
  imageAlt: string;
}

export const productCategories: ProductCategoryInfo[] = [
  {
    slug: "rods",
    name: "Fishing rods",
    description: "Spinning, casting, and trolling setups.",
    image: "/assets/optimized/fishing-rods-480.webp",
    imageSrcSet:
      "/assets/optimized/fishing-rods-480.webp 480w, /assets/optimized/fishing-rods-960.webp 960w",
    imageAlt: "A selection of fishing rods in a tackle shop",
  },
  {
    slug: "reels",
    name: "Fishing reels",
    description: "Find a reel to balance your next setup.",
    image: "/assets/optimized/fishing-reels-480.webp",
    imageSrcSet:
      "/assets/optimized/fishing-reels-480.webp 480w, /assets/optimized/fishing-reels-960.webp 960w",
    imageAlt: "Fishing reels displayed in an outfitter shop",
  },
  {
    slug: "lures",
    name: "Lures",
    description: "Hard baits, soft plastics, and more.",
    image: "/assets/optimized/fishing-lures-480.webp",
    imageSrcSet:
      "/assets/optimized/fishing-lures-480.webp 480w, /assets/optimized/fishing-lures-960.webp 960w",
    imageAlt: "A fishing lure swimming through clear water",
  },
  {
    slug: "tackle",
    name: "Tackle & accessories",
    description: "Useful essentials for days on the water.",
    image: "/assets/optimized/fishing-tackle-480.webp",
    imageSrcSet:
      "/assets/optimized/fishing-tackle-480.webp 480w, /assets/optimized/fishing-tackle-960.webp 960w",
    imageAlt: "A small fishing boat tied up on a quiet lake",
  },
  {
    slug: "clothing",
    name: "Fishing clothing",
    description: "Layers for changing weather on the water.",
    image: "/assets/optimized/fishing-clothing-480.webp",
    imageSrcSet:
      "/assets/optimized/fishing-clothing-480.webp 480w, /assets/optimized/fishing-clothing-960.webp 960w",
    imageAlt: "An angler fishing from the shore in a rain jacket",
  },
];

export const mockProducts: MockProduct[] = [
  {
    id: "berkley-cullshad",
    name: "Berkley CullShad 6 in.",
    category: "lures",
    summary: "Soft swimbait · Albino Shad",
    image: "/assets/cullshad.webp",
    imageAlt: "White soft-plastic swimbait lure",
    imageRole: "product",
    offers: [
      {
        retailer: "Great Canadian Outdoors",
        mode: "online",
        priceCad: 24.99,
        location: "Online · sample listing",
        note: "Illustrative shipping details",
      },
      {
        retailer: "Northern Tackle Co.",
        mode: "nearby",
        priceCad: 27.49,
        location: "Winnipeg, MB · sample listing",
        sampleDistanceKm: 18,
        note: "Illustrative local listing",
      },
      {
        retailer: "Lake & Lure Supply",
        mode: "online",
        priceCad: 29.99,
        location: "Online · sample listing",
        note: "Illustrative shipping details",
      },
    ],
  },
  {
    id: "medium-spinning-rod",
    name: "7 ft medium spinning rod",
    category: "rods",
    summary: "One-piece · Medium power · Fast action",
    image: "/assets/optimized/fishing-rods-480.webp",
    imageSrcSet:
      "/assets/optimized/fishing-rods-480.webp 480w, /assets/optimized/fishing-rods-960.webp 960w",
    imageAlt: "Fishing rods arranged in a tackle shop",
    imageRole: "illustrative",
    offers: [
      {
        retailer: "Northern Tackle Co.",
        mode: "nearby",
        priceCad: 119.99,
        location: "Winnipeg, MB · sample listing",
        sampleDistanceKm: 18,
        note: "Illustrative local listing",
      },
      {
        retailer: "Great Canadian Outdoors",
        mode: "online",
        priceCad: 129.99,
        location: "Online · sample listing",
        note: "Illustrative shipping details",
      },
    ],
  },
  {
    id: "2500-spinning-reel",
    name: "2500-size spinning reel",
    category: "reels",
    summary: "Front drag · 6.2:1 gear ratio",
    image: "/assets/optimized/fishing-reels-480.webp",
    imageSrcSet:
      "/assets/optimized/fishing-reels-480.webp 480w, /assets/optimized/fishing-reels-960.webp 960w",
    imageAlt: "Fishing reels on display in a tackle shop",
    imageRole: "illustrative",
    offers: [
      {
        retailer: "Lake & Lure Supply",
        mode: "online",
        priceCad: 89.99,
        location: "Online · sample listing",
        note: "Illustrative shipping details",
      },
      {
        retailer: "Northern Tackle Co.",
        mode: "nearby",
        priceCad: 94.99,
        location: "Winnipeg, MB · sample listing",
        sampleDistanceKm: 18,
        note: "Illustrative local listing",
      },
    ],
  },
  {
    id: "tackle-storage-kit",
    name: "Everyday tackle storage kit",
    category: "tackle",
    summary: "Utility box · Assorted compartments",
    image: "/assets/optimized/fishing-tackle-480.webp",
    imageSrcSet:
      "/assets/optimized/fishing-tackle-480.webp 480w, /assets/optimized/fishing-tackle-960.webp 960w",
    imageAlt: "Fishing boat on a quiet lake; illustrative category imagery",
    imageRole: "illustrative",
    offers: [
      {
        retailer: "Great Canadian Outdoors",
        mode: "online",
        priceCad: 34.99,
        location: "Online · sample listing",
        note: "Illustrative shipping details",
      },
      {
        retailer: "Northern Tackle Co.",
        mode: "nearby",
        priceCad: 37.99,
        location: "Winnipeg, MB · sample listing",
        sampleDistanceKm: 18,
        note: "Illustrative local listing",
      },
    ],
  },
  {
    id: "packable-rain-shell",
    name: "Packable rain shell",
    category: "clothing",
    summary: "Lightweight outer layer · Unisex fit",
    image: "/assets/optimized/fishing-clothing-480.webp",
    imageSrcSet:
      "/assets/optimized/fishing-clothing-480.webp 480w, /assets/optimized/fishing-clothing-960.webp 960w",
    imageAlt: "An angler in a rain shell beside the water",
    imageRole: "illustrative",
    offers: [
      {
        retailer: "Lake & Lure Supply",
        mode: "online",
        priceCad: 139.99,
        location: "Online · sample listing",
        note: "Illustrative shipping details",
      },
    ],
  },
];

export const mockRetailers: MockRetailer[] = [
  {
    name: "Great Canadian Outdoors",
    location: "Online · sample listing",
    description: "An illustrative online retailer entry for the demo catalogue.",
    modes: ["online"],
    categories: ["rods", "reels", "lures", "tackle", "clothing"],
  },
  {
    name: "Northern Tackle Co.",
    location: "Winnipeg, Manitoba · sample listing",
    description: "An illustrative independent-shop entry for the demo catalogue.",
    modes: ["nearby"],
    categories: ["rods", "reels", "lures", "tackle"],
  },
  {
    name: "Lake & Lure Supply",
    location: "Online · sample listing",
    description: "An illustrative online retailer entry for the demo catalogue.",
    modes: ["online"],
    categories: ["reels", "lures", "clothing"],
  },
];

export function getLowestMockPrice(product: MockProduct): number {
  return Math.min(...product.offers.map((offer) => offer.priceCad));
}

export function getCategoryName(category: ProductCategory): string {
  return (
    productCategories.find((item) => item.slug === category)?.name ??
    "Fishing gear"
  );
}
