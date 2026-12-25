// chat_completion → "chat" · image_edit → "image edit"
export const kindLabel = (kind = '') =>
  kind ? kind.replace(/_(completion|generation)$/, '').replaceAll('_', ' ') : 'unknown'
