[**vkUnmapMemory**](https://docs.vulkan.org/refpages/latest/refpages/source/vkUnmapMemory.html) — Unmap a previously mapped memory object

To unmap a memory object once host access to it is no longer needed by the application, call:

```c
// Provided by VK_VERSION_1_0
void vkUnmapMemory(
    VkDevice device,
    VkDeviceMemory memory);
```

## Parameters

- `device` is the logical device that owns the memory.
- `memory` is the memory object to be unmapped.

## Description

Calling `vkUnmapMemory` is equivalent to calling [vkUnmapMemory2](https://docs.vulkan.org/refpages/latest/refpages/source/vkUnmapMemory2.html) with an empty `pNext` chain and `flags` set to zero.

### Valid Usage

- `memory` **must** be currently host mapped

### Host Synchronization

- Host access to `memory` **must** be externally synchronized

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html), [VkDeviceMemory](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceMemory.html)
