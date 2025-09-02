import { IContributeType, IExtension, IMoleculeContext } from '@dtinsight/molecule';
import { useState, useEffect, useRef } from 'react';

// 自定义文章列表+预览视图（左右可拖动）
function FeedItemsView({ feedId }: { feedId: number }) {
	const [items, setItems] = useState<any[]>([]);
	const [loading, setLoading] = useState(false);
	const [error, setError] = useState<string | null>(null);
	const [active, setActive] = useState<any | null>(null);
	const [leftWidth, setLeftWidth] = useState<number>(320);
	const containerRef = useRef<HTMLDivElement | null>(null);
	const draggingRef = useRef<boolean>(false);

	useEffect(() => {
		let mounted = true;
		const load = async () => {
			setLoading(true);
			setError(null);
			try {
				const res = await fetch(`/api/rss/feeds/${feedId}/items?limit=200`);
				const json = await res.json();
				if (json && json.code === 0) {
					if (mounted) {
						setItems(json.data || []);
						setActive((json.data || [])[0] || null);
					}
				} else {
					setError(json?.message || '加载失败');
				}
			} catch (e: any) {
				setError(e?.message || '网络错误');
			} finally {
				setLoading(false);
			}
		};
		load();
		return () => { mounted = false; };
	}, [feedId]);

	useEffect(() => {
		const onMove = (e: MouseEvent) => {
			if (!draggingRef.current || !containerRef.current) return;
			const rect = containerRef.current.getBoundingClientRect();
			const min = 220;
			const max = Math.max(320, rect.width - 260);
			const next = Math.min(max, Math.max(min, e.clientX - rect.left));
			setLeftWidth(next);
		};
		const onUp = () => { draggingRef.current = false; };
		document.addEventListener('mousemove', onMove);
		document.addEventListener('mouseup', onUp);
		return () => {
			document.removeEventListener('mousemove', onMove);
			document.removeEventListener('mouseup', onUp);
		};
	}, []);

	if (loading) return <div style={{ padding: 12 }}>加载中...</div>;
	if (error) return <div style={{ padding: 12, color: '#c33' }}>加载失败：{error}</div>;

	return (
		<div ref={containerRef} style={{ display: 'flex', height: '100%', width: '100%' }}>
			<div style={{ width: leftWidth, borderRight: '1px solid #2d2d2d', overflow: 'auto' }}>
				<ul style={{ listStyle: 'none', padding: 0, margin: 0 }}>
					{items.map((it: any) => (
						<li
							key={it.id}
							onClick={() => setActive(it)}
							style={{ padding: '10px 8px', cursor: 'pointer', background: active?.id === it.id ? '#1f2633' : 'transparent', borderBottom: '1px solid #2d2d2d' }}
						>
							<div style={{ color: active?.id === it.id ? '#c5d1ff' : '#e5e7eb', fontWeight: 600 }}>{it.title}</div>
						</li>
					))}
				</ul>
			</div>
			<div
				style={{ width: 4, cursor: 'col-resize', background: 'transparent' }}
				onMouseDown={() => { draggingRef.current = true; }}
			/>
			<div style={{ flex: 1, overflow: 'auto', padding: 12 }}>
				{active ? (
					<div dangerouslySetInnerHTML={{ __html: active.content || '' }} />
				) : (
					<div style={{ color: '#777' }}>请选择一篇文章</div>
				)}
			</div>
		</div>
	);
}

// RSS 订阅源列表组件（接收上下文）
function RssSidebarView({ context }: { context: IMoleculeContext }) {
	const [feeds, setFeeds] = useState<any[]>([]);
	const [loading, setLoading] = useState(false);
	const [error, setError] = useState<string | null>(null);

	useEffect(() => {
		fetchFeeds();
	}, []);

	const fetchFeeds = async () => {
		setLoading(true);
		setError(null);
		try {
			const response = await fetch('/api/rss/feeds');
			const json = await response.json();
			if (json && json.code === 0) {
				setFeeds(json.data?.items || []);
			} else {
				setFeeds([]);
				setError(json?.message || '加载失败');
			}
		} catch (e: any) {
			setFeeds([]);
			setError(e?.message || '网络错误');
		} finally {
			setLoading(false);
		}
	};

	const openFeedInEditor = (feed: any) => {
		const tabId = `rss_feed_${feed.id}`;
		// 若已打开则激活已有实例（参考 ExtensionManager 逻辑）
		const existingTab = context.editor.getState().groups?.flatMap(group => group.tabs || []).find(tab => tab.id === tabId);
		if (existingTab) {
			const existingGroup = context.editor.getState().groups?.find(group => group.tabs?.some(tab => tab.id === tabId));
			if (existingGroup) {
				context.editor.setActiveGroup(existingGroup.id);
				context.editor.setCurrent(tabId, existingGroup.id);
			}
			return;
		}
		// 新开标签
		context.editor.open(
			{
				id: tabId,
				name: feed.name,
				icon: 'rss',
				breadcrumb: [
					{ id: 'rss', name: 'RSS' },
					{ id: String(feed.id), name: feed.name }
				],
				render: () => <FeedItemsView feedId={feed.id} />,
			},
			context.editor.getState().groups?.at(0)?.id
		);
	};

	const addFeed = async () => {
		const name = prompt('请输入 RSS 源名称:');
		const url = prompt('请输入 RSS 源 URL:');
		
		if (name && url) {
			try {
				const response = await fetch('/api/rss/feeds', {
					method: 'POST',
					headers: { 'Content-Type': 'application/json' },
					body: JSON.stringify({ name, url, enabled: true })
				});
				const json = await response.json();
				if (json && json.code === 0) {
					fetchFeeds();
				} else {
					alert(json?.message || '创建失败');
				}
			} catch (err) {
				alert('网络错误');
			}
		}
	};

	if (loading) {
		return <div style={{ padding: 12 }}>加载中...</div>;
	}

	if (error) {
		return <div style={{ padding: 12, color: '#c33' }}>加载失败：{error}</div>;
	}

	return (
		<div style={{ padding: 12 }}>
			<div style={{ marginBottom: 12, display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
				<h2 style={{ margin: 0 }}>RSS 订阅</h2>
				<button onClick={addFeed} style={{ padding: '6px 10px', fontSize: 12, cursor: 'pointer' }}>添加订阅</button>
			</div>

			{feeds.length === 0 ? (
				<div style={{ textAlign: 'center', padding: '24px 0', color: '#666' }}>
					暂无 RSS 订阅源
					<br />
					<small>点击“添加订阅”开始使用</small>
				</div>
			) : (
				<ul style={{ listStyle: 'none', padding: 0, margin: 0 }}>
					{feeds.map((feed) => (
						<li key={feed.id} onClick={() => openFeedInEditor(feed)} style={{ padding: 8, margin: '6px 0', border: '1px solid #2d2d2d', borderRadius: 4, cursor: 'pointer' }}>
							<div style={{ fontWeight: 600 }}>{feed.name}</div>
							<div style={{ fontSize: 12, color: '#888', marginTop: 4 }}>{feed.description || feed.site_url || feed.url}</div>
							<div style={{ fontSize: 11, color: '#999', marginTop: 4 }}>状态：{feed.enabled ? '启用' : '禁用'}</div>
						</li>
					))}
				</ul>
			)}
		</div>
	);
}

export const RssExtension: IExtension = {
	id: 'rss',
	name: 'RSS 阅读器',
	contributes: {
		[IContributeType.Modules]: {
			menuBar: undefined,
		},
	},
	activate(molecule: IMoleculeContext) {
		try { molecule.activityBar.add({ id: 'rss', name: 'RSS 阅读', icon: 'rss', alignment: 'top' }); } catch {}
		molecule.sidebar.add({ id: 'rss', name: 'RSS 阅读', render: () => <RssSidebarView context={molecule} /> });
		molecule.notification.add({ id: 'rss-extension-activated', value: 'RSS 扩展已启用，可以在侧边栏查看 RSS 订阅' });
	},
	dispose(molecule: IMoleculeContext) {
		try { molecule.sidebar.remove('rss'); } catch {}
		try { molecule.activityBar.remove('rss'); } catch {}
		molecule.notification.add({ id: 'rss-extension-disposed', value: 'RSS 扩展已禁用' });
	},
};


