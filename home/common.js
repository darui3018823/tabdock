// 2025 TabDock: darui3018823 All rights reserved.
// All works created by darui3018823 associated with this repository are the intellectual property of darui3018823.
// Packages and other third-party materials used in this repository are subject to their respective licenses and copyrights.
// This code Version: 5.25.x_common-r1

// 共有ユーティリティ。index.html で他のスクリプトより先に読み込むこと。
(() => {
    'use strict';

    // HTMLエスケープ。innerHTML やテンプレートリテラルへ動的な値を埋め込む際は必ず通すこと。
    // テキストノード・ダブル/シングルクォート属性値の両方で安全。
    function escapeHtml(value) {
        return String(value ?? '')
            .replace(/&/g, '&amp;')
            .replace(/</g, '&lt;')
            .replace(/>/g, '&gt;')
            .replace(/"/g, '&quot;')
            .replace(/'/g, '&#39;');
    }

    // ログイン中のユーザー名を取得する。account.js の getLoggedInUser があれば
    // それを優先し、なければ localStorage から直接読む。
    function getLoggedInUsername() {
        try {
            if (typeof window.getLoggedInUser === 'function') {
                const user = window.getLoggedInUser();
                if (user?.username) return user.username;
            }
            const stored = localStorage.getItem('tabdock_user');
            if (stored) {
                const parsed = JSON.parse(stored);
                if (parsed?.username) return parsed.username;
            }
        } catch (error) {
            console.warn('ユーザー情報の取得に失敗しました:', error);
        }
        return null;
    }

    window.escapeHtml = escapeHtml;
    window.getLoggedInUsername = getLoggedInUsername;
})();
