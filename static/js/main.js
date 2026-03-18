// Reaction handling (like/dislike) via AJAX
async function react(targetType, targetId, value, btn) {
    try {
        const formData = new FormData();
        formData.append('target_type', targetType);
        formData.append('target_id', targetId);
        formData.append('value', value);

        const response = await fetch('/react', {
            method: 'POST',
            body: formData,
        });

        if (response.status === 401) {
            const data = await response.json();
            if (data.error === 'login_required') {
                window.location.href = '/login';
                return;
            }
        }

        if (!response.ok) throw new Error('Reaction failed');

        const data = await response.json();

        // Update counts
        const likesEl = document.getElementById(`likes-${targetType}-${targetId}`);
        const dislikesEl = document.getElementById(`dislikes-${targetType}-${targetId}`);
        if (likesEl) likesEl.textContent = data.likes;
        if (dislikesEl) dislikesEl.textContent = data.dislikes;

        // Toggle active states on sibling buttons
        const parent = btn.parentElement;
        const buttons = parent.querySelectorAll('.vote-btn, .reaction-btn');
        buttons.forEach(b => {
            if (b !== btn) b.classList.remove('active');
        });

        // Toggle the clicked button
        btn.classList.toggle('active');

    } catch (err) {
        console.error('Reaction error:', err);
    }
}

// Image preview for post creation
function previewImage(input) {
    const preview = document.getElementById('image-preview');
    const previewImg = document.getElementById('preview-img');
    const fileLabel = document.getElementById('file-label');

    if (input.files && input.files[0]) {
        const reader = new FileReader();
        reader.onload = function(e) {
            previewImg.src = e.target.result;
            preview.style.display = 'block';
            fileLabel.style.display = 'none';
        };
        reader.readAsDataURL(input.files[0]);
    }
}

function clearImage() {
    const input = document.querySelector('input[type="file"]');
    const preview = document.getElementById('image-preview');
    const fileLabel = document.getElementById('file-label');

    input.value = '';
    preview.style.display = 'none';
    fileLabel.style.display = 'flex';
}

// Smooth scroll to comments
document.addEventListener('DOMContentLoaded', function() {
    if (window.location.hash === '#comments') {
        const el = document.getElementById('comments');
        if (el) {
            setTimeout(() => {
                el.scrollIntoView({ behavior: 'smooth', block: 'start' });
            }, 100);
        }
    }
});
