import { useEffect, useState } from "react";

import {
  generateMyVisitorCard,
  getMyVisitorCard,
  myVisitorCardFileUrl,
} from "../api/visitor-card";
import type { MyVisitorCardState } from "../types/visitor-card";

interface VisitorCardSectionProps {
  initialState: MyVisitorCardState | null;
  currentDisplayName: string;
}

function formatGeneratedAt(value: string | null): string {
  if (!value) return "";
  const parsed = new Date(value);
  if (Number.isNaN(parsed.getTime())) return value;
  return parsed.toLocaleString("zh-CN", { hour12: false });
}

export function VisitorCardSection({
  initialState,
  currentDisplayName,
}: VisitorCardSectionProps) {
  const [state, setState] = useState<MyVisitorCardState | null>(initialState);
  const [submitting, setSubmitting] = useState(false);
  const [error, setError] = useState("");

  const card = state?.card ?? null;
  const status = card?.status ?? "unissued";

  useEffect(() => {
    let cancelled = false;
    void getMyVisitorCard()
      .then((next) => {
        if (!cancelled) setState(next);
      })
      .catch(() => undefined);
    return () => {
      cancelled = true;
    };
  }, [currentDisplayName]);

  useEffect(() => {
    if (status !== "pending") return;
    let cancelled = false;
    const timer = window.setInterval(() => {
      void getMyVisitorCard()
        .then((next) => {
          if (!cancelled) setState(next);
        })
        .catch(() => undefined);
    }, 2000);
    return () => {
      cancelled = true;
      window.clearInterval(timer);
    };
  }, [status]);

  async function handleGenerate() {
    setSubmitting(true);
    setError("");
    try {
      const next = await generateMyVisitorCard();
      setState(next);
    } catch (cause) {
      setError(cause instanceof Error ? cause.message : "生成请求失败，请稍后重试");
    } finally {
      setSubmitting(false);
    }
  }

  const cacheKey = card?.generatedAt ?? card?.templateVersion ?? "1";
  const nameOutdated =
    Boolean(card?.displayNameSnapshot) &&
    Boolean(currentDisplayName) &&
    card?.displayNameSnapshot !== currentDisplayName;
  const shouldShowRefreshTip =
    status === "done" && (Boolean(state?.needsRefresh) || nameOutdated);

  return (
    <section id="visitor-card" className="account-visitor-card">
      <h2>我的冬日访客卡片</h2>
      <p className="visitor-card-intro">
        由后台统一模板与服务端 Node 无头浏览器渲染生成，可下载高清图片留念或导出 A4 横版 PDF 直接打印。
      </p>

      {error ? <p className="visitor-card-status is-error" role="alert">{error}</p> : null}

      {status === "pending" ? (
        <p className="visitor-card-status">
          正在由服务端队列渲染你的专属卡片，通常需要 1 ~ 3 秒，完成后会自动显示…
        </p>
      ) : null}

      {status === "failed" ? (
        <p className="visitor-card-status is-error" role="alert">
          上次生成未能完成{card?.errorMessage ? `：${card.errorMessage}` : "，请点击下方按钮重试"}
        </p>
      ) : null}

      {shouldShowRefreshTip ? (
        <p className="visitor-card-status">
          站点已发布新版模板{nameOutdated ? "或你的显示名称已更新" : ""}，可点击“重新生成 / 更新卡片”获取最新版本。
        </p>
      ) : null}

      {card?.hasPng ? (
        <div className="visitor-card-preview-box">
          <img
            src={myVisitorCardFileUrl("png", false, cacheKey)}
            alt="我的冬日访客卡片"
            loading="lazy"
          />
          <div className="visitor-card-meta">
            <span>编号：{card.cardNo}</span>
            <span>签名昵称：{card.displayNameSnapshot || currentDisplayName}</span>
            <span>模板版本：v{card.templateVersion}</span>
            {card.generatedAt ? <span>生成时间：{formatGeneratedAt(card.generatedAt)}</span> : null}
          </div>
        </div>
      ) : null}

      <div className="visitor-card-actions">
        <button
          type="button"
          disabled={submitting || status === "pending"}
          onClick={() => void handleGenerate()}
        >
          {submitting || status === "pending"
            ? "生成中..."
            : card?.hasPng
              ? "重新生成 / 更新卡片"
              : "生成我的冬日访客卡片"}
        </button>

        {card?.hasPng ? (
          <a
            className="visitor-card-download-link"
            href={myVisitorCardFileUrl("png", true, cacheKey)}
          >
            下载高清图片 (PNG)
          </a>
        ) : null}

        {card?.hasPdf ? (
          <a
            className="visitor-card-download-link"
            href={myVisitorCardFileUrl("pdf", true, cacheKey)}
          >
            下载打印版 (A4 PDF)
          </a>
        ) : null}
      </div>
    </section>
  );
}
