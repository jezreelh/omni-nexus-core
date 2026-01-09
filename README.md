# OmniNexus Core 🚀

**Enterprise Omnichannel Orchestrator & Dynamic Pricing Engine**

Este proyecto es una simulación de un sistema distribuido de alto rendimiento para retail. Resuelve problemas críticos como la sobreventa (overselling), sincronización de inventario en tiempo real y ajuste dinámico de precios.

## 🏗 Arquitectura

El sistema sigue una arquitectura **Hexagonal (Ports & Adapters)** y está diseñado bajo patrones **Event-Driven**.

### Tech Stack
- **Core Backend:** Go (Golang) para alta concurrencia.
- **Adapters:** Node.js (NestJS).
- **Database:** PostgreSQL (Transaccional ACID).
- **Caching & Locking:** Redis.
- **Messaging:** RabbitMQ.
- **Infrastructure:** Docker & Docker Compose.

## ⚡️ Quick Start

1. Clonar el repositorio
2. Levantar infraestructura:
   ```bash
   docker-compose -f infra/docker-compose.yml up -d