[**VK_AMD_draw_indirect_count**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_AMD_draw_indirect_count.html) — device extension

## Description

This extension allows an application to source the number of draws for indirect drawing commands from a buffer. This enables applications to generate an arbitrary number of drawing commands and execute them without host intervention.

## Promotion to `VK_KHR_draw_indirect_count`

All functionality in this extension is included in `VK_KHR_draw_indirect_count`, with the suffix changed to KHR. The original type, enum, and command names are still available as aliases of the core functionality.

## New Commands

- [vkCmdDrawIndexedIndirectCountAMD](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdDrawIndexedIndirectCountAMD.html)
- [vkCmdDrawIndirectCountAMD](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdDrawIndirectCountAMD.html)

## New Enum Constants

- `VK_AMD_DRAW_INDIRECT_COUNT_EXTENSION_NAME`
- `VK_AMD_DRAW_INDIRECT_COUNT_SPEC_VERSION`
