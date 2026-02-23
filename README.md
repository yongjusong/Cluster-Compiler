# Cluster-Compiler

## 프로젝트 목표
JSON 파일로 노드 정보를 입력받아, Ceph 기반 멀티 노드 클러스터를 어떻게 연결하면 좋은지 네트워크 토폴로지를 시각화하는 프로그램을 만든다.

## 1차 구현 범위 (MVP)
- 입력: 클러스터 노드 목록이 담긴 JSON 파일
- 처리: Ceph 배치 원칙(모니터/OSD 분산, 장애 도메인 고려, 네트워크 분리)을 반영한 연결 추천
- 출력:
  - 사람이 읽기 쉬운 텍스트 요약
  - Graphviz(DOT) 기반 토폴로지 파일(필요 시 PNG/SVG 렌더링)

## 입력 JSON 초안 스키마
```json
{
  "cluster_name": "ceph-prod-a",
  "network": {
    "public_cidr": "10.10.0.0/24",
    "cluster_cidr": "10.20.0.0/24"
  },
  "nodes": [
    {
      "id": "node-01",
      "role_hint": ["mon", "mgr", "osd"],
      "rack": "rack-a",
      "cpu_cores": 16,
      "memory_gb": 64,
      "storage": [
        { "type": "ssd", "size_gb": 960, "count": 2 },
        { "type": "hdd", "size_gb": 8000, "count": 6 }
      ],
      "nics": [
        { "name": "eth0", "speed_gbps": 10, "network": "public" },
        { "name": "eth1", "speed_gbps": 25, "network": "cluster" }
      ]
    }
  ]
}
```

## 설계 원칙 (Ceph 중심)
1. **Public / Cluster 네트워크 분리 우선**
   - 클라이언트 트래픽(public)과 복제/백필(cluster) 트래픽 분리를 권장.
2. **MON 최소 3개, 장애 도메인 분산**
   - 가능하면 서로 다른 랙에 분산 배치.
3. **OSD 균형 배치**
   - 랙/노드별 디스크 수를 기준으로 편중을 줄임.
4. **병목 회피**
   - cluster 네트워크 대역폭 부족 시 경고 제공.

## 개발 계획

### Phase 0: 요구사항 고정
- JSON 필드 확정(필수/선택 구분)
- MVP 출력 포맷 확정(DOT + 텍스트 리포트)
- Ceph 기본 정책 테이블 정의(예: MON 3개, 복제계수 3 기본)

### Phase 1: 파서 및 검증기
- JSON 스키마 정의 및 검증기 구현
- 잘못된 입력에 대한 에러 메시지 표준화
- 예제 입력 3종 작성(소형/중형/불균형)

### Phase 2: 토폴로지 추천 엔진
- 노드 리소스 기반 역할 추천(MON/MGR/OSD)
- 랙 기반 장애 도메인 인식 로직
- 네트워크 링크 구성 로직(스위치/세그먼트 연결)
- 제약 위반 시 경고 시스템(예: MON 2개 이하)

### Phase 3: 시각화 및 결과물 생성
- DOT 생성기 구현
- 범례(노드 역할, 네트워크 종류) 포함
- 텍스트 리포트 생성
  - 역할 배치 결과
  - 네트워크 권장사항
  - 위험 포인트/개선 제안

### Phase 4: 검증 및 샘플 시나리오
- Golden test(입력 JSON → 예상 DOT/리포트)
- 경계 케이스 테스트
  - NIC 1개만 있는 노드
  - 단일 랙 환경
  - OSD 과밀 노드

### Phase 5: 사용자 경험 개선
- CLI 인터페이스 제공
  - `cluster-compiler plan --input cluster.json --out ./out`
- 출력물 자동 렌더링 옵션(`--render svg`)
- 요약 점수(토폴로지 건강도) 도입

## 산출물 구조 제안
- `examples/`: 샘플 JSON
- `schemas/`: JSON 스키마
- `src/parser/`: 입력 파싱/검증
- `src/planner/`: Ceph 배치/추천 엔진
- `src/renderer/`: DOT/리포트 출력
- `tests/`: 시나리오 및 Golden test

## 향후 확장 아이디어
- Ceph 외 Kubernetes, GlusterFS 프로파일 추가
- 비용 기반 최적화(최소 장비/최대 성능)
- 대화형 UI(웹)로 드래그 앤 드롭 편집
