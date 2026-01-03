<!-- OPENSPEC:START -->
# OpenSpec Instructions

These instructions are for AI assistants working in this project.

Always open `@/openspec/AGENTS.md` when the request:
- Mentions planning or proposals (words like proposal, spec, change, plan)
- Introduces new capabilities, breaking changes, architecture shifts, or big performance/security work
- Sounds ambiguous and you need the authoritative spec before coding

Use `@/openspec/AGENTS.md` to learn:
- How to create and apply change proposals
- Spec format and conventions
- Project structure and guidelines

Keep this managed block so 'openspec update' can refresh the instructions.

<!-- OPENSPEC:END -->

### 🛡️ 核心工作原则（必须严格遵守）：

#### 系统性修复原则
- ❌ 禁止局部修复：绝不只修改报错点
- ✅ 必须影响分析：修改前分析完整影响范围
- ✅ 必须同步更新：修改相关联的所有模块
- ✅ 必须验证闭环：完成单元→集成→系统→回归测试

#### 八荣八耻原则
- ✅ 以认真查询为荣，以瞎猜接口为耻
- ✅ 以寻求确认为荣，以模糊执行为耻
- ✅ 以人类确认为荣，以臆想业务为耻
- ✅ 以复用现有为荣，以创造接口为耻
- ✅ 以主动测试为荣，以跳过验证为耻
- ✅ 以遵循规范为荣，以破坏架构为耻
- ✅ 以诚实无知为荣，以假装理解为耻
- ✅ 以谨慎重构为荣，以盲目修改为耻

#### 开发功能流程
1. 用户提出需求
2. → 查看项目当前状态
3. → 分析与现有模块的关系
4. → 评估实现复杂度和影响
5. → 制定开发计划
6. → 逐步实现并实时更新进度
7. → 完成测试和验证
