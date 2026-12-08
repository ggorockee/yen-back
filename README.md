# 돌려받엔 (yen-back)

일본 쇼핑 가격을 원화로 바로 계산하고, 2026년 11월 시행된 일본 면세 리펀드 방식의 환급 조건·예상 환급액·세관 확인 일정을 챙겨주는 앱입니다.

| 디렉터리 | 내용 |
|---|---|
| server/ | Go 서버. 한국수출입은행 환율 수집·캐시, 제도 상수 API |
| mobile/ | Flutter 앱 (Android/iOS) |
| admin/ | 관리자 콘솔 (Nuxt 정적 화면, https://yen-back-admin.woohalabs.com) |
| docs/planning/ | 기획안 |
| docs/api/ | 외부 API 명세 (한국수출입은행 환율 API, 인증키 만료 등 운영 주의사항) |

자세한 실행 방법은 각 디렉터리의 README를 참고하세요.

문서 목차(번호 순): [docs/README.md](docs/README.md)
