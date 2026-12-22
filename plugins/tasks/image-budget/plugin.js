export const meta = {
  apiVersion: 1,
  key: "image-budget",
  name: { en: "Image budget", zh: "图片总量预算" },
  description: {
    en: "Replaces the oldest images of a long conversation with a note to fit a limit",
    zh: "长对话的图片总量超限时，把最早的图片换成文字说明",
  },
  version: "1.0.0",
  author: { name: "QuantumNous" },
  // A failure sends the images as they are; the upstream then applies its own
  // limit.
  optional: true,
  configSchema: {
    type: "object",
    properties: {
      // The default leaves room under vLLM's
      // VLLM_MAX_MEDIA_REQUEST_DECODE_BYTES, 715827880 unless set.
      maxBytes: {
        type: "integer",
        title: { en: "Decoded image budget", zh: "图片解码总量上限" },
        description: {
          en: "Width × height × 4 of every image in the request, added up, whatever the file sizes",
          zh: "请求中每张图片的宽 × 高 × 4 之和，与文件大小无关",
        },
        unit: "byte",
        minimum: 1000000,
        default: 660000000,
      },
      // Removing images one by one would change the start of the conversation
      // on every turn, and the upstream could not reuse its prompt cache.
      batchPercent: {
        type: "integer",
        title: { en: "Share removed at a time", zh: "每次移除的比例" },
        description: {
          en: "Percentage of the budget; higher keeps the upstream prompt cache valid for longer and removes more images",
          zh: "占上限的百分比，越高上游提示缓存保持越久，移除的图片也越多",
        },
        minimum: 1,
        maximum: 100,
        default: 25,
      },
      placeholder: {
        type: "string",
        title: { en: "Replacement text", zh: "替换文本" },
        description: { en: "The model reads this in the place of each removed image", zh: "模型在被移除图片的位置看到的文字" },
        minLength: 1,
        maxLength: 1000,
        default: "[An earlier image was removed to fit the request limit. Open it again if you still need it.]",
      },
    },
  },
  samples: [
    {
      name: { en: "Two images in a conversation", zh: "对话中有两张图片" },
      lang: "en",
      format: "openai",
      body: {
        model: "gpt-4o-mini",
        messages: [
          { role: "user", content: [{ type: "text", text: "What is in this picture?" }, "[sample-image]"] },
          { role: "assistant", content: "A landscape." },
          { role: "user", content: [{ type: "text", text: "And in this one?" }, "[sample-image]"] },
        ],
      },
    },
    {
      name: { en: "Two images in a conversation", zh: "对话中有两张图片" },
      lang: "zh",
      format: "openai",
      body: {
        model: "gpt-4o-mini",
        messages: [
          { role: "user", content: [{ type: "text", text: "这张图片里有什么？" }, "[sample-image]"] },
          { role: "assistant", content: "一处风景。" },
          { role: "user", content: [{ type: "text", text: "这一张呢？" }, "[sample-image]"] },
        ],
      },
    },
  ],
};

// The host takes at most 512 patch operations from one call.
const MAX_OPERATIONS = 512;

// The content part that holds an image, by the path of its media string, and
// the text part each protocol takes in its place.
const IMAGE_PARTS = [
  // Chat Completions and Claude, whose tool results nest their content.
  { path: /^(\/messages\/(\d+)\/content\/\d+(?:\/content\/\d+)?)\//, text: (text) => ({ type: "text", text: text }) },
  { path: /^(\/input\/(\d+)\/(?:content|output)\/\d+)\//, text: (text) => ({ type: "input_text", text: text }) },
  { path: /^(\/contents\/(\d+)\/parts\/\d+)\//, text: (text) => ({ text: text }) },
];

// Responses items without a role are the model's own, such as reasoning and
// function calls, except the outputs the client answers them with.
function fromModel(item) {
  if (item.role) return item.role === "assistant" || item.role === "model";
  return !String(item.type || "").endsWith("_output");
}

export function outbound(ctx, req) {
  const config = ctx.config;
  const images = (req.media || []).filter((media) => /^image\//i.test(media.mimeType) && media.width && media.height);
  const size = (image) => image.width * image.height * 4;
  const over = images.reduce((total, image) => total + size(image), 0) - config.maxBytes;
  if (over <= 0) return { action: "continue" };

  // The newest input keeps its images: the last user message, and all that
  // follows the model's last output.
  const items = [req.body.messages, req.body.input, req.body.contents].find(Array.isArray) || [];
  const lastUser = items.findLastIndex((item) => item.role === "user");
  const lastOutput = items.findLastIndex(fromModel);

  // Whole batches, so the same images stay removed until the next one is due.
  const batch = (config.maxBytes * config.batchPercent) / 100;
  const target = Math.ceil(over / batch) * batch;
  const ops = [];
  let removed = 0;
  for (const image of images) {
    if (removed >= target || ops.length >= MAX_OPERATIONS) break;
    const part = IMAGE_PARTS.find((candidate) => candidate.path.test(image.path));
    if (!part) continue;
    const [, path, item] = part.path.exec(image.path);
    if (Number(item) === lastUser || Number(item) > lastOutput) continue;
    ops.push({ op: "replace", path: path, value: part.text(config.placeholder) });
    removed += size(image);
  }
  if (ops.length === 0) return { action: "continue" };
  return {
    action: "continue",
    effects: [{ type: "json.patch", ops: ops }],
    notice: {
      en: "The oldest images were removed to fit the request limit",
      zh: "为符合请求限制，已移除最早的图片",
    },
  };
}
