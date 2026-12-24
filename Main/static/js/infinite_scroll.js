(function () {
	'use strict';

	const configElement = document.getElementById('news-config');
	const grid = document.querySelector('[data-news-grid]');
	const loadZone = document.querySelector('[data-load-zone]');
	const loader = document.querySelector('[data-loader]');
	const endMessage = document.querySelector('[data-end-message]');

	if (!configElement || !grid || !loadZone || !loader || !endMessage) {
		return;
	}

	let config;

	try {
		config = JSON.parse(configElement.textContent);
	} catch (error) {
		console.error('Некорректная конфигурация загрузки новостей:', error);
		return;
	}

	let page = Number(config.page || 0);
	let hasMore = Boolean(config.hasMore);
	let isLoading = false;
	let observer;

	function createArticleCard(article) {
		const card = document.createElement('article');
		card.className = 'article-card';

		const link = document.createElement('a');
		link.className = 'card-link';
		link.href = article.link;
		link.target = '_blank';
		link.rel = 'noopener noreferrer';

		const imageBlock = document.createElement('div');
		imageBlock.className = 'card-image';

		const image = document.createElement('img');
		image.src = article.picture_link;
		image.alt = article.title;
		image.loading = 'lazy';
		imageBlock.appendChild(image);

		const body = document.createElement('div');
		body.className = 'card-body';

		const meta = document.createElement('div');
		meta.className = 'card-meta';

		const source = document.createElement('span');
		source.className = 'source';
		source.textContent = article.source;

		const time = document.createElement('time');
		time.dateTime = article.published_at;
		time.textContent = article.published;

		meta.appendChild(source);
		meta.appendChild(time);

		const title = document.createElement('h3');
		title.textContent = article.title;

		const description = document.createElement('p');
		description.textContent = article.description;

		const button = document.createElement('span');
		button.className = 'read-button';
		button.textContent = 'Читать';

		body.appendChild(meta);
		body.appendChild(title);
		body.appendChild(description);
		body.appendChild(button);

		link.appendChild(imageBlock);
		link.appendChild(body);
		card.appendChild(link);

		return card;
	}

	function showLoader(show) {
		loader.hidden = !show;
	}

	async function loadMore() {
		if (isLoading || !hasMore || page < 1) {
			return;
		}

		isLoading = true;
		showLoader(true);

		const params = new URLSearchParams({
			page: String(page),
			limit: String(config.limit || 9),
			q: config.query || ''
		});

		try {
			const response = await fetch(`${config.apiUrl}?${params.toString()}`, {
				headers: {
					'Accept': 'application/json'
				}
			});

			if (!response.ok) {
				throw new Error(`API responded with status ${response.status}`);
			}

			const data = await response.json();
			const articles = Array.isArray(data.articles) ? data.articles : [];

			articles.forEach(function (article) {
				grid.appendChild(createArticleCard(article));
			});

			hasMore = Boolean(data.hasMore);
			page = hasMore ? Number(data.page || page) + 1 : 0;

			if (!hasMore) {
				endMessage.hidden = false;
				if (observer) {
					observer.disconnect();
				}
			}
		} catch (error) {
			console.error('Не удалось загрузить новые новости:', error);
		} finally {
			isLoading = false;
			showLoader(false);
		}
	}

	function initObserver() {
		if (!hasMore || typeof IntersectionObserver === 'undefined') {
			return;
		}

		observer = new IntersectionObserver(function (entries) {
			if (entries.some(function (entry) { return entry.isIntersecting; })) {
				loadMore();
			}
		}, {
			root: null,
			rootMargin: '300px 0px',
			threshold: 0
		});

		observer.observe(loadZone);
	}

	initObserver();
})();