[**VK_KHR_bind_memory2**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_bind_memory2.html) — device extension

## Description

This extension provides versions of [vkBindBufferMemory](https://docs.vulkan.org/refpages/latest/refpages/source/vkBindBufferMemory.html) and [vkBindImageMemory](https://docs.vulkan.org/refpages/latest/refpages/source/vkBindImageMemory.html) that allow multiple bindings to be performed at once, and are extensible.

This extension also introduces [VK\_IMAGE\_CREATE\_ALIAS\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateFlagBits.html), which allows “identical” images that alias the same memory to interpret the contents consistently, even across image layout changes.

## Promotion to Vulkan 1.1

All functionality in this extension is included in core Vulkan 1.1, with the KHR suffix omitted. The original type, enum, and command names are still available as aliases of the core functionality.

## New Commands

- [vkBindBufferMemory2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkBindBufferMemory2KHR.html)
- [vkBindImageMemory2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkBindImageMemory2KHR.html)

## New Structures

- [VkBindBufferMemoryInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkBindBufferMemoryInfoKHR.html)
- [VkBindImageMemoryInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkBindImageMemoryInfoKHR.html)

## New Enum Constants

- `VK_KHR_BIND_MEMORY_2_EXTENSION_NAME`
- `VK_KHR_BIND_MEMORY_2_SPEC_VERSION`
- Extending [VkImageCreateFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateFlagBits.html):

  - [VK\_IMAGE\_CREATE\_ALIAS\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateFlagBits.html)
- Extending [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html):

  - [VK\_STRUCTURE\_TYPE\_BIND\_BUFFER\_MEMORY\_INFO\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
  - [VK\_STRUCTURE\_TYPE\_BIND\_IMAGE\_MEMORY\_INFO\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
