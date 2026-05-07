function isPDF(url: string) {
  return url.toLowerCase().endsWith('.pdf') || url.includes('.pdf?')
}

export default function FilePreview({ src, className }: { src: string; className?: string }) {
  if (isPDF(src)) {
    return (
      <iframe
        src={src}
        className={className || 'w-full h-[500px] rounded-xl border-0'}
        title="文件预览"
      />
    )
  }

  return <img src={src} alt="预览" className={className || 'w-full'} />
}
