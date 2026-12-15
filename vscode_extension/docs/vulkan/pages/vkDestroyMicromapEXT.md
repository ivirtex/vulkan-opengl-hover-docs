[**vkDestroyMicromapEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/vkDestroyMicromapEXT.html) — Destroy a micromap object

To destroy a micromap, call:

```c
// Provided by VK_EXT_opacity_micromap
void vkDestroyMicromapEXT(
    VkDevice device,
    VkMicromapEXT micromap,
    const VkAllocationCallbacks* pAllocator);
```

## Parameters

- `device` is the logical device that destroys the micromap.
- `micromap` is the micromap to destroy.
- `pAllocator` controls host memory allocation as described in the [Memory Allocation](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#memory-allocation) chapter.

### Valid Usage

- The [`VkPhysicalDeviceOpacityMicromapFeaturesEXT`::`micromap`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-micromapEXT) feature **must** be enabled
- All submitted commands that refer to `micromap` **must** have completed execution
- If `VkAllocationCallbacks` were provided when `micromap` was created, a compatible set of callbacks **must** be provided here
- If no `VkAllocationCallbacks` were provided when `micromap` was created, `pAllocator` **must** be `NULL`

### Host Synchronization

- Host access to `micromap` **must** be externally synchronized

## See Also

[VK\_EXT\_opacity\_micromap](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_opacity_micromap.html), [VkAllocationCallbacks](https://docs.vulkan.org/refpages/latest/refpages/source/VkAllocationCallbacks.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html), [VkMicromapEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMicromapEXT.html)
