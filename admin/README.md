# yen-back admin

돌려받엔 관리자 콘솔 (Nuxt 4 정적 SPA + Nuxt UI). 운영 주소 https://yen-back-admin.woohalabs.com, API 는 같은 서버의 `/admin/v1`.

| 명령 | 내용 |
|------|------|
| `npm ci` | 설치 |
| `NUXT_PUBLIC_API_BASE=http://localhost:8080 npm run dev` | 로컬 실행 (서버에 ADMIN_ORIGIN=http://localhost:3000 필요) |
| `npm run lint` / `npm run typecheck` / `npm test` | 검사 |
| `npm run generate` | 정적 파일 생성 (`.output/public`, Docker 이미지가 nginx 로 서빙) |

로그인·설정·배포·감시는 [docs/4-관리자/4.1-관리자-콘솔.md](../docs/4-관리자/4.1-관리자-콘솔.md).
