export type BlockType = 'paragraph' | 'heading' | 'image' | 'audio' | 'video';

export interface EditorBlock {
  id: string;
  type: BlockType;
  data: Record<string, unknown>;
}

export interface RawContentBlock {
  type: string;
  data: Record<string, unknown>;
}

export interface BlogEditorController {
  getBlocks: () => RawContentBlock[];
  hasPendingUploads: () => boolean;
}

function makeBlockId(): string {
  return Math.random().toString(36).substring(2, 9);
}

async function parseErrorMsg(res: Response, fallback: string): Promise<{ code: string; message: string }> {
  const data = await res.json().catch(() => null);
  return {
    code: data && typeof data.code === 'string' ? data.code : 'HTTP_ERROR',
    message: data && typeof data.message === 'string' && data.message ? data.message : fallback,
  };
}

export function initBlogBlockEditor(opts: {
  blocksContainer: HTMLElement | null;
  blockCountEl: HTMLElement | null;
  addBlockButtons: NodeListOf<Element>;
  initialBlocks?: RawContentBlock[];
}): BlogEditorController {
  const { blocksContainer, blockCountEl, addBlockButtons, initialBlocks = [] } = opts;

  const blocks: EditorBlock[] = initialBlocks.map((b) => ({
    id: makeBlockId(),
    type: (['paragraph', 'heading', 'image', 'audio', 'video'].includes(b.type)
      ? b.type
      : 'paragraph') as BlockType,
    data: { ...(b.data || {}) },
  }));

  let activeUploads = 0;

  function updateCount() {
    if (blockCountEl) blockCountEl.textContent = String(blocks.length);
  }

  function renderBlocks() {
    if (!blocksContainer) return;
    blocksContainer.replaceChildren();

    blocks.forEach((block, index) => {
      const item = document.createElement('div');
      item.className = 'card bg-base-200/40 border border-base-200 rounded-box p-4 shadow-xs';
      item.dataset.id = block.id;

      const headerDiv = document.createElement('div');
      headerDiv.className = 'flex justify-between items-center mb-2';

      const badge = document.createElement('span');
      badge.className = 'badge badge-ghost badge-xs font-medium';
      badge.textContent = `بلوک #${index + 1}`;
      headerDiv.appendChild(badge);

      const actionsDiv = document.createElement('div');
      actionsDiv.className = 'flex gap-1';

      const btnUp = document.createElement('button');
      btnUp.type = 'button';
      btnUp.className = 'btn-move-up btn btn-ghost btn-xs';
      btnUp.title = 'انتقال به بالا';
      btnUp.textContent = 'بالا';
      if (index === 0) btnUp.disabled = true;
      btnUp.addEventListener('click', () => {
        if (index > 0) {
          const temp = blocks[index];
          blocks[index] = blocks[index - 1];
          blocks[index - 1] = temp;
          renderBlocks();
        }
      });
      actionsDiv.appendChild(btnUp);

      const btnDown = document.createElement('button');
      btnDown.type = 'button';
      btnDown.className = 'btn-move-down btn btn-ghost btn-xs';
      btnDown.title = 'انتقال به پایین';
      btnDown.textContent = 'پایین';
      if (index === blocks.length - 1) btnDown.disabled = true;
      btnDown.addEventListener('click', () => {
        if (index < blocks.length - 1) {
          const temp = blocks[index];
          blocks[index] = blocks[index + 1];
          blocks[index + 1] = temp;
          renderBlocks();
        }
      });
      actionsDiv.appendChild(btnDown);

      const btnRemove = document.createElement('button');
      btnRemove.type = 'button';
      btnRemove.className = 'btn-remove-block btn btn-error btn-ghost btn-xs text-error';
      btnRemove.title = 'حذف بلوک';
      btnRemove.textContent = 'حذف';
      btnRemove.addEventListener('click', () => {
        blocks.splice(index, 1);
        renderBlocks();
        updateCount();
      });
      actionsDiv.appendChild(btnRemove);

      headerDiv.appendChild(actionsDiv);
      item.appendChild(headerDiv);

      if (block.type === 'paragraph') {
        const typeLabel = document.createElement('div');
        typeLabel.className = 'text-xs font-semibold text-primary mb-1';
        typeLabel.textContent = 'پاراگراف متن';
        item.appendChild(typeLabel);

        const textarea = document.createElement('textarea');
        textarea.className = 'textarea textarea-bordered textarea-sm w-full block-input-text';
        textarea.rows = 3;
        textarea.placeholder = 'متن پاراگراف را اینجا بنویسید...';
        textarea.value = typeof block.data.text === 'string' ? block.data.text : '';
        textarea.addEventListener('input', (e) => {
          block.data.text = (e.target as HTMLTextAreaElement).value;
        });
        item.appendChild(textarea);
      } else if (block.type === 'heading') {
        const typeLabel = document.createElement('div');
        typeLabel.className = 'text-xs font-semibold text-primary mb-1';
        typeLabel.textContent = 'تیتر (Heading)';
        item.appendChild(typeLabel);

        const flexDiv = document.createElement('div');
        flexDiv.className = 'flex gap-2';

        const select = document.createElement('select');
        select.className = 'select select-bordered select-sm w-36 block-input-level';
        [2, 3, 4].forEach((lvl) => {
          const opt = document.createElement('option');
          opt.value = String(lvl);
          opt.textContent = lvl === 2 ? 'H2 (تیتر اصلی)' : lvl === 3 ? 'H3 (تیتر فرعی)' : 'H4 (زیرتیتر)';
          if (Number(block.data.level || 2) === lvl) opt.selected = true;
          select.appendChild(opt);
        });
        select.addEventListener('change', (e) => {
          block.data.level = Number((e.target as HTMLSelectElement).value);
        });
        flexDiv.appendChild(select);

        const input = document.createElement('input');
        input.type = 'text';
        input.className = 'input input-bordered input-sm flex-1 block-input-text font-bold';
        input.placeholder = 'عنوان تیتر...';
        input.value = typeof block.data.text === 'string' ? block.data.text : '';
        input.addEventListener('input', (e) => {
          block.data.text = (e.target as HTMLInputElement).value;
        });
        flexDiv.appendChild(input);

        item.appendChild(flexDiv);
      } else {
        const typeName = block.type === 'image' ? 'تصویر' : block.type === 'audio' ? 'صوت / پادکست' : 'ویدئو';
        const acceptType =
          block.type === 'image'
            ? 'image/jpeg,image/png,image/webp,.jpg,.jpeg,.png,.webp'
            : block.type === 'audio'
              ? 'audio/mpeg,.mp3'
              : 'video/mp4,.mp4';

        const typeLabel = document.createElement('div');
        typeLabel.className = 'text-xs font-semibold text-primary mb-1';
        typeLabel.textContent = `فایل ${typeName}`;
        item.appendChild(typeLabel);

        const colDiv = document.createElement('div');
        colDiv.className = 'flex flex-col gap-2';

        const rowDiv = document.createElement('div');
        rowDiv.className = 'flex gap-2 items-center flex-wrap';

        const filePicker = document.createElement('input');
        filePicker.type = 'file';
        filePicker.className = 'block-file-picker hidden';
        filePicker.accept = acceptType;
        rowDiv.appendChild(filePicker);

        const chooseBtn = document.createElement('button');
        chooseBtn.type = 'button';
        chooseBtn.className = 'btn btn-outline btn-primary btn-xs btn-choose-file';
        chooseBtn.textContent = block.data.media_id ? 'تغییر فایل' : 'بارگذاری فایل جدید';
        chooseBtn.addEventListener('click', () => filePicker.click());
        rowDiv.appendChild(chooseBtn);

        const retryBtn = document.createElement('button');
        retryBtn.type = 'button';
        retryBtn.className = 'hidden btn btn-warning btn-xs btn-retry-block-finalize';
        retryBtn.textContent = 'تلاش مجدد نهایی‌سازی';
        rowDiv.appendChild(retryBtn);

        const uploadStatus = document.createElement('span');
        const currentMediaId = typeof block.data.media_id === 'string' ? block.data.media_id : '';
        uploadStatus.className = `upload-status text-xs ${
          currentMediaId ? 'text-success font-medium' : 'text-base-content/60'
        }`;
        uploadStatus.textContent = currentMediaId
          ? `فایل متصل است (ID: ${currentMediaId.slice(0, 8)}...)`
          : 'فایلی انتخاب نشده است.';
        rowDiv.appendChild(uploadStatus);

        colDiv.appendChild(rowDiv);

        let pendingUploadId = '';

        async function runBlockFinalize(uploadId: string) {
          chooseBtn.disabled = true;
          retryBtn.disabled = true;
          uploadStatus.className = 'upload-status text-xs text-base-content/70';
          uploadStatus.textContent = 'در حال نهایی‌سازی و تایید فایل...';

          try {
            const finRes = await fetch('/api/admin/media/finalize', {
              method: 'POST',
              headers: { 'Content-Type': 'application/json' },
              body: JSON.stringify({ upload_id: uploadId }),
            });

            if (finRes.ok) {
              const asset = await finRes.json().catch(() => null);
              if (
                asset &&
                typeof asset.id === 'string' &&
                asset.id &&
                asset.access_class === 'public' &&
                asset.validation_status === 'verified'
              ) {
                block.data.media_id = asset.id;
                pendingUploadId = '';
                retryBtn.classList.add('hidden');
                uploadStatus.className = 'upload-status text-xs text-success font-medium';
                uploadStatus.textContent = `فایل تایید و متصل شد (${asset.original_name})`;
                return;
              }
              uploadStatus.className = 'upload-status text-xs text-error font-medium';
              uploadStatus.textContent = 'فایل تاییدشدهٔ عمومی از سرویس رسانه دریافت نشد.';
              return;
            }

            const err = await parseErrorMsg(finRes, 'خطا در نهایی‌سازی فایل.');
            const retryable =
              finRes.status === 409 ||
              finRes.status === 502 ||
              finRes.status === 503 ||
              finRes.status === 504 ||
              err.code === 'FINALIZATION_IN_PROGRESS';
            if (retryable) {
              pendingUploadId = uploadId;
              retryBtn.classList.remove('hidden');
            } else {
              pendingUploadId = '';
              retryBtn.classList.add('hidden');
            }
            uploadStatus.className = 'upload-status text-xs text-error font-medium';
            uploadStatus.textContent = `خطا: ${err.message}`;
          } catch {
            pendingUploadId = uploadId;
            retryBtn.classList.remove('hidden');
            uploadStatus.className = 'upload-status text-xs text-error font-medium';
            uploadStatus.textContent = 'خطای شبکه هنگام نهایی‌سازی. می‌توانید دوباره تلاش کنید.';
          } finally {
            chooseBtn.disabled = false;
            retryBtn.disabled = false;
          }
        }

        retryBtn.addEventListener('click', async () => {
          if (!pendingUploadId) return;
          activeUploads += 1;
          try {
            await runBlockFinalize(pendingUploadId);
          } finally {
            activeUploads = Math.max(0, activeUploads - 1);
          }
        });

        filePicker.addEventListener('change', async () => {
          const file = filePicker.files?.[0];
          if (!file) return;

          activeUploads += 1;
          chooseBtn.disabled = true;
          retryBtn.classList.add('hidden');
          pendingUploadId = '';
          uploadStatus.className = 'upload-status text-xs text-base-content/70';
          uploadStatus.textContent = 'در حال دریافت لینک آپلود مستقیم...';

          const mimeType = file.type || 'application/octet-stream';
          try {
            const reqRes = await fetch('/api/admin/media/upload-url', {
              method: 'POST',
              headers: { 'Content-Type': 'application/json' },
              body: JSON.stringify({
                original_name: file.name,
                mime_type: mimeType,
                size_bytes: file.size,
                access_class: 'public',
              }),
            });

            if (!reqRes.ok) {
              const err = await parseErrorMsg(reqRes, 'صدور مجوز آپلود رد شد.');
              uploadStatus.className = 'upload-status text-xs text-error font-medium';
              uploadStatus.textContent = `خطا: ${err.message}`;
              return;
            }

            const uploadData = await reqRes.json().catch(() => null);
            const uploadId = typeof uploadData?.upload_id === 'string' ? uploadData.upload_id : '';
            const uploadUrl = typeof uploadData?.upload_url === 'string' ? uploadData.upload_url : '';
            if (!uploadId || !uploadUrl) {
              uploadStatus.className = 'upload-status text-xs text-error font-medium';
              uploadStatus.textContent = 'پاسخ صدور لینک آپلود ناقص است.';
              return;
            }

            uploadStatus.textContent = 'در حال ارسال فایل...';
            const putRes = await fetch(uploadUrl, {
              method: 'PUT',
              body: file,
              headers: { 'Content-Type': mimeType },
            });
            if (!putRes.ok) {
              uploadStatus.className = 'upload-status text-xs text-error font-medium';
              uploadStatus.textContent = `ارسال فایل با خطا مواجه شد (کد ${putRes.status}).`;
              return;
            }

            await runBlockFinalize(uploadId);
          } catch {
            uploadStatus.className = 'upload-status text-xs text-error font-medium';
            uploadStatus.textContent = 'خطا در ارتباط با سرور یا فضای ذخیره‌سازی.';
          } finally {
            activeUploads = Math.max(0, activeUploads - 1);
            chooseBtn.disabled = false;
            filePicker.value = '';
          }
        });

        const captionInput = document.createElement('input');
        captionInput.type = 'text';
        captionInput.className = 'input input-bordered input-sm w-full block-input-caption text-xs';
        captionInput.placeholder = 'توضیح یا زیرنویس فایل...';
        captionInput.value = typeof block.data.caption === 'string' ? block.data.caption : '';
        captionInput.addEventListener('input', (e) => {
          block.data.caption = (e.target as HTMLInputElement).value;
        });
        colDiv.appendChild(captionInput);

        item.appendChild(colDiv);
      }

      blocksContainer.appendChild(item);
    });

    updateCount();
  }

  addBlockButtons.forEach((btn) => {
    btn.addEventListener('click', (e) => {
      const target = e.currentTarget as HTMLElement;
      const type = (target.dataset.type || 'paragraph') as BlockType;
      blocks.push({
        id: makeBlockId(),
        type,
        data:
          type === 'heading'
            ? { level: 2, text: '' }
            : type === 'paragraph'
              ? { text: '' }
              : { caption: '' },
      });
      renderBlocks();
    });
  });

  renderBlocks();

  return {
    getBlocks: () => blocks.map((b) => ({ type: b.type, data: b.data })),
    hasPendingUploads: () => activeUploads > 0,
  };
}
