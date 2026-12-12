import {
  getLowestMockPrice,
  mockProducts,
  productCategories,
  type MockProduct,
} from "@/data/mock-data";

const form = document.querySelector<HTMLFormElement>("#catalog-filters");
const cards = Array.from(
  document.querySelectorAll<HTMLElement>("[data-product-card]"),
);
const resultsCount = document.querySelector<HTMLElement>("#results-count");
const emptyState = document.querySelector<HTMLElement>("#empty-state");
const productGrid = document.querySelector<HTMLElement>("#product-grid");
const comparePanel = document.querySelector<HTMLElement>("#compare-panel");
const compareList = document.querySelector<HTMLUListElement>("#compare-list");
const compareStatus = document.querySelector<HTMLElement>("#compare-status");
const clearFiltersButton = document.querySelector<HTMLButtonElement>("#clear-filters");
const emptyClearButton = document.querySelector<HTMLButtonElement>("#empty-clear");
const clearComparisonButton =
  document.querySelector<HTMLButtonElement>("#clear-comparison");
const sortControl = document.querySelector<HTMLSelectElement>("#filter-sort");
const productById = new Map(mockProducts.map((product) => [product.id, product]));
const selectedProducts = new Set<string>();

if (form && productGrid) {
  const queryInput = form.elements.namedItem("q") as HTMLInputElement;
  const categoryInput = form.elements.namedItem("category") as HTMLSelectElement;
  const modeInput = form.elements.namedItem("mode") as HTMLSelectElement;
  const locationInput = form.elements.namedItem("location") as HTMLInputElement;
  const radiusInput = form.elements.namedItem("radius") as HTMLSelectElement;

  const params = new URLSearchParams(window.location.search);
  queryInput.value = params.get("q") ?? "";
  const category = params.get("category") ?? "";
  categoryInput.value = productCategories.some((item) => item.slug === category)
    ? category
    : "";
  modeInput.value = ["online", "nearby"].includes(params.get("mode") ?? "")
    ? (params.get("mode") as "online" | "nearby")
    : "everywhere";
  locationInput.value = params.get("location") ?? "";
  radiusInput.value = ["10", "25", "50", "100", "250"].includes(
    params.get("radius") ?? "",
  )
    ? (params.get("radius") ?? "25")
    : "25";

  const productForCard = (card: HTMLElement): MockProduct | undefined =>
    productById.get(card.dataset.productId ?? "");

  const updateQueryString = () => {
    const nextParams = new URLSearchParams();
    const values = new FormData(form);
    for (const [key, value] of values.entries()) {
      if (typeof value === "string" && value.trim()) {
        nextParams.set(key, value.trim());
      }
    }

    const queryString = nextParams.toString();
    window.history.replaceState(
      null,
      "",
      `${window.location.pathname}${queryString ? `?${queryString}` : ""}`,
    );
  };

  const sortCards = () => {
    const sort = sortControl?.value ?? "featured";
    const sortedCards = [...cards].sort((a, b) => {
      const productA = productForCard(a);
      const productB = productForCard(b);
      if (!productA || !productB) return 0;
      if (sort === "price-low") {
        return getLowestMockPrice(productA) - getLowestMockPrice(productB);
      }
      if (sort === "price-high") {
        return getLowestMockPrice(productB) - getLowestMockPrice(productA);
      }
      if (sort === "name") return productA.name.localeCompare(productB.name);
      return mockProducts.indexOf(productA) - mockProducts.indexOf(productB);
    });
    sortedCards.forEach((card) => productGrid.append(card));
  };

  const applyFilters = (updateUrl = false) => {
    const query = queryInput.value.trim().toLocaleLowerCase();
    const selectedCategory = categoryInput.value;
    const selectedMode = modeInput.value;
    const locationQuery = locationInput.value.trim().toLocaleLowerCase();
    const radius = Number(radiusInput.value);
    let visibleCount = 0;

    cards.forEach((card) => {
      const product = productForCard(card);
      if (!product) return;

      const haystack = [
        product.name,
        product.summary,
        product.category,
        productCategories.find((item) => item.slug === product.category)?.name ?? "",
        ...product.offers.flatMap((offer) => [offer.retailer, offer.location]),
      ]
        .join(" ")
        .toLocaleLowerCase();
      const categoryMatches =
        !selectedCategory || product.category === selectedCategory;
      const textMatches = !query || haystack.includes(query);
      const modeMatches =
        selectedMode === "everywhere" ||
        product.offers.some((offer) => {
          if (offer.mode !== selectedMode) return false;
          if (selectedMode === "nearby" && offer.sampleDistanceKm !== undefined) {
            if (offer.sampleDistanceKm > radius) return false;
          }
          return (
            !locationQuery || offer.location.toLocaleLowerCase().includes(locationQuery)
          );
        });
      const isVisible = categoryMatches && textMatches && modeMatches;

      card.hidden = !isVisible;
      if (isVisible) visibleCount += 1;
    });

    sortCards();
    if (resultsCount) {
      resultsCount.textContent = `Showing ${visibleCount} of ${mockProducts.length} example products`;
    }
    if (emptyState) emptyState.hidden = visibleCount > 0;
    if (productGrid) productGrid.hidden = visibleCount === 0;
    if (updateUrl) updateQueryString();
  };

  const renderComparison = () => {
    if (!comparePanel || !compareList) return;
    comparePanel.hidden = selectedProducts.size === 0;
    compareList.replaceChildren();

    for (const id of selectedProducts) {
      const product = productById.get(id);
      if (!product) continue;

      const item = document.createElement("li");
      item.textContent = `${product.name} — mock low price $${getLowestMockPrice(product).toFixed(2)} CAD`;
      compareList.append(item);
    }
  };

  cards.forEach((card) => {
    const button = card.querySelector<HTMLButtonElement>("[data-compare-button]");
    const productId = card.dataset.productId;
    if (!button || !productId) return;

    button.addEventListener("click", () => {
      if (selectedProducts.has(productId)) {
        selectedProducts.delete(productId);
        button.setAttribute("aria-pressed", "false");
        button.textContent = "Compare";
        if (compareStatus) compareStatus.textContent = "";
      } else if (selectedProducts.size < 3) {
        selectedProducts.add(productId);
        button.setAttribute("aria-pressed", "true");
        button.textContent = "Added";
        if (compareStatus) {
          compareStatus.textContent = `${selectedProducts.size} of 3 items selected.`;
        }
      } else if (compareStatus) {
        compareStatus.textContent = "Compare up to 3 products at a time.";
      }
      renderComparison();
    });
  });

  const clearComparison = () => {
    selectedProducts.clear();
    cards.forEach((card) => {
      const button = card.querySelector<HTMLButtonElement>("[data-compare-button]");
      button?.setAttribute("aria-pressed", "false");
      if (button) button.textContent = "Compare";
    });
    if (compareStatus) compareStatus.textContent = "";
    renderComparison();
  };

  clearComparisonButton?.addEventListener("click", clearComparison);
  form.addEventListener("submit", (event) => {
    event.preventDefault();
    applyFilters(true);
  });
  form.addEventListener("input", () => applyFilters(true));
  form.addEventListener("change", () => applyFilters(true));
  clearFiltersButton?.addEventListener("click", () => {
    form.reset();
    queryInput.value = "";
    categoryInput.value = "";
    modeInput.value = "everywhere";
    locationInput.value = "";
    radiusInput.value = "25";
    if (sortControl) sortControl.value = "featured";
    applyFilters(true);
  });
  emptyClearButton?.addEventListener("click", () => {
    form.reset();
    queryInput.value = "";
    categoryInput.value = "";
    modeInput.value = "everywhere";
    locationInput.value = "";
    radiusInput.value = "25";
    if (sortControl) sortControl.value = "featured";
    applyFilters(true);
  });

  applyFilters();
}
