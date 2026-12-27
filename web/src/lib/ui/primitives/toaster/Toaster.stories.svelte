<script module>
	import { defineMeta } from '@storybook/addon-svelte-csf';
	import Toaster from './Toaster.svelte';

	const { Story } = defineMeta({
		title: 'Primitives/Toaster',
		component: Toaster
	});
</script>

<script lang="ts">
	import { toast } from 'svelte-sonner';
	import GlobalNotificationToastBody from '#lib/features/global-notification/components/GlobalNotificationToastBody.svelte';
	import GlobalNotificationToastIcon from '#lib/features/global-notification/components/GlobalNotificationToastIcon.svelte';

	function triggerGlobalNotification(allowNeverShow = true) {
		toast('全站通知', {
			icon: GlobalNotificationToastIcon,
			description: GlobalNotificationToastBody,
			componentProps: {
				content: allowNeverShow
					? '站点今晚 23:00–23:30 将进行例行维护，期间评论提交可能会短暂不可用。\n阅读和浏览不受影响，感谢理解。'
					: '新版本已上线，支持实时内容热更新与更流畅的阅读体验。',
				allowNeverShow,
				onNeverShow: () => {
					toast.info('已记住「不再提示」');
				}
			},
			duration: Infinity,
			closeButton: true,
			class:
				'border-l-2 border-l-jade-500 dark:border-l-jade-400 [&_[data-icon]]:text-jade-600 dark:[&_[data-icon]]:text-jade-400',
			classes: {
				description: 'whitespace-pre-wrap'
			}
		});
	}

	function triggerReadingProgress(duration = Infinity) {
		toast('上次读到 68%', {
			duration,
			action: {
				label: '继续阅读',
				onClick: () => {
					toast.success('已跳转到上次阅读位置');
				}
			}
		});
	}

	function triggerRealtimeActivity(duration = Infinity) {
		toast('评论区有新动静', {
			description: '在「Svelte 5 迁移手记」下出现新评论：写得很透彻，直接踩中了我之前遇到的坑。',
			duration,
			action: {
				label: '去围观',
				onClick: () => {
					toast.info('已打开对应页面');
				}
			}
		});
	}

	function triggerConfirmAction(duration = Infinity) {
		toast('检测到本地草稿', {
			description: '是否恢复 10 分钟前未提交的评论内容？',
			duration,
			action: {
				label: '恢复',
				onClick: () => {
					toast.success('草稿已恢复');
				}
			},
			cancel: {
				label: '丢弃',
				onClick: () => {}
			}
		});
	}

	function triggerStackedPreview() {
		toast.dismiss();
		triggerGlobalNotification(true);
		triggerRealtimeActivity(Infinity);
		toast.success('代码已复制到剪贴板', { duration: Infinity });
	}

	function triggerGlobalNotificationVariants() {
		toast.dismiss();
		triggerGlobalNotification(false);
		triggerGlobalNotification(true);
	}

	function triggerActionVariants() {
		toast.dismiss();
		triggerConfirmAction(Infinity);
		triggerRealtimeActivity(Infinity);
		triggerReadingProgress(Infinity);
	}

	function triggerSemanticVariants() {
		toast.dismiss();
		toast.error('点赞失败，请稍后重试', { duration: Infinity });
		toast.warning('网络波动，正在尝试重连实时通道', { duration: Infinity });
		toast.info('该页面没有评论区', { duration: Infinity });
		toast.success('作者修改了内容，已为您自动更新了呀！', { duration: Infinity });
	}

	function autoTrigger(_node: HTMLElement, trigger: () => void) {
		toast.dismiss();
		queueMicrotask(trigger);
		return {
			destroy() {
				toast.dismiss();
			}
		};
	}

	const btnClass =
		'rounded-default border border-ink-200 bg-ink-0 px-3 py-1.5 text-xs font-medium text-ink-800 transition-colors hover:bg-ink-50 dark:border-ink-700 dark:bg-ink-900 dark:text-ink-200 dark:hover:bg-ink-800';
	const primaryBtnClass =
		'rounded-default bg-jade-600 px-3 py-1.5 text-xs font-medium text-white transition-colors hover:bg-jade-500';
</script>

<Story name="Playground">
	{#snippet template()}
		<Toaster />
		<div class="space-y-4 p-6">
			<div class="space-y-2">
				<p class="text-[11px] font-medium text-ink-500 dark:text-ink-400">组合堆叠场景</p>
				<div class="flex flex-wrap gap-2">
					<button type="button" onclick={triggerStackedPreview} class={primaryBtnClass}>
						堆叠预览（全站通知 + 动态 + 短提示）
					</button>
					<button type="button" onclick={triggerSemanticVariants} class={btnClass}>
						一次弹出全部语义状态
					</button>
					<button
						type="button"
						onclick={() => toast.dismiss()}
						class="rounded-default border border-ink-200 px-3 py-1.5 text-xs text-ink-500 transition-colors hover:text-ink-800 dark:border-ink-700 dark:text-ink-400 dark:hover:text-ink-200"
					>
						清空全部
					</button>
				</div>
			</div>

			<div class="space-y-2">
				<p class="text-[11px] font-medium text-ink-500 dark:text-ink-400">全站通知与带动作通知</p>
				<div class="flex flex-wrap gap-2">
					<button type="button" onclick={() => triggerGlobalNotification(true)} class={btnClass}>
						全站通知（含不再提示）
					</button>
					<button type="button" onclick={() => triggerGlobalNotification(false)} class={btnClass}>
						全站通知（仅关闭）
					</button>
					<button type="button" onclick={() => triggerReadingProgress(6000)} class={btnClass}>
						阅读进度恢复（继续阅读）
					</button>
					<button type="button" onclick={() => triggerRealtimeActivity(9000)} class={btnClass}>
						实时动态（去围观）
					</button>
					<button type="button" onclick={() => triggerConfirmAction(8000)} class={btnClass}>
						双按钮动作（恢复 / 丢弃）
					</button>
				</div>
			</div>

			<div class="space-y-2">
				<p class="text-[11px] font-medium text-ink-500 dark:text-ink-400">语义状态通知</p>
				<div class="flex flex-wrap gap-2">
					<button
						type="button"
						onclick={() => toast.success('代码已复制到剪贴板')}
						class={btnClass}
					>
						Success
					</button>
					<button type="button" onclick={() => toast.info('该页面没有评论区')} class={btnClass}>
						Info
					</button>
					<button
						type="button"
						onclick={() => toast.warning('网络波动，正在尝试重连实时通道')}
						class={btnClass}
					>
						Warning
					</button>
					<button
						type="button"
						onclick={() => toast.error('点赞失败，请稍后重试')}
						class={btnClass}
					>
						Error
					</button>
				</div>
			</div>
		</div>
	{/snippet}
</Story>

<Story name="StackedPreview">
	{#snippet template()}
		<Toaster />
		<div use:autoTrigger={triggerStackedPreview} class="space-y-2 p-6">
			<p class="text-xs text-ink-500 dark:text-ink-400">
				右上角已自动弹出 3 层堆叠（前排短提示 + 中排实时动态 +
				后排长全站通知），鼠标移入可查看展开效果。
			</p>
			<div class="flex gap-2">
				<button type="button" onclick={triggerStackedPreview} class={primaryBtnClass}>
					重新触发堆叠
				</button>
				<button type="button" onclick={() => toast.dismiss()} class={btnClass}>清空</button>
			</div>
		</div>
	{/snippet}
</Story>

<Story name="GlobalNotification">
	{#snippet template()}
		<Toaster />
		<div use:autoTrigger={triggerGlobalNotificationVariants} class="space-y-2 p-6">
			<p class="text-xs text-ink-500 dark:text-ink-400">
				展示「含不再提示」与「仅关闭」两种全站通知变体，悬停可展开对比。
			</p>
			<div class="flex gap-2">
				<button type="button" onclick={triggerGlobalNotificationVariants} class={primaryBtnClass}>
					重新触发
				</button>
				<button type="button" onclick={() => toast.dismiss()} class={btnClass}>清空</button>
			</div>
		</div>
	{/snippet}
</Story>

<Story name="ActionToasts">
	{#snippet template()}
		<Toaster />
		<div use:autoTrigger={triggerActionVariants} class="space-y-2 p-6">
			<p class="text-xs text-ink-500 dark:text-ink-400">
				展示站点内的带按钮通知：阅读进度恢复、实时动态、以及双按钮动作样式。
			</p>
			<div class="flex gap-2">
				<button type="button" onclick={triggerActionVariants} class={primaryBtnClass}>
					重新触发
				</button>
				<button type="button" onclick={() => toast.dismiss()} class={btnClass}>清空</button>
			</div>
		</div>
	{/snippet}
</Story>

<Story name="SemanticStates">
	{#snippet template()}
		<Toaster />
		<div use:autoTrigger={triggerSemanticVariants} class="space-y-2 p-6">
			<p class="text-xs text-ink-500 dark:text-ink-400">
				展示 Success / Info / Warning / Error 四类语义通知，悬停可全部展开查看。
			</p>
			<div class="flex gap-2">
				<button type="button" onclick={triggerSemanticVariants} class={primaryBtnClass}>
					重新触发
				</button>
				<button type="button" onclick={() => toast.dismiss()} class={btnClass}>清空</button>
			</div>
		</div>
	{/snippet}
</Story>
