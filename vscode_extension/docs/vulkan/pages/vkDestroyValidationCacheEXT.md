[**vkDestroyValidationCacheEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/vkDestroyValidationCacheEXT.html) — Destroy a validation cache object

To destroy a validation cache, call:

```c
// Provided by VK_EXT_validation_cache
void vkDestroyValidationCacheEXT(
    VkDevice device,
    VkValidationCacheEXT validationCache,
    const VkAllocationCallbacks* pAllocator);
```

## Parameters

- `device` is the logical device that destroys the validation cache object.
- `validationCache` is the handle of the validation cache to destroy.
- `pAllocator` controls host memory allocation as described in the [Memory Allocation](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#memory-allocation) chapter.

### Valid Usage

- If `VkAllocationCallbacks` were provided when `validationCache` was created, a compatible set of callbacks **must** be provided here
- If no `VkAllocationCallbacks` were provided when `validationCache` was created, `pAllocator` **must** be `NULL`

### Host Synchronization

- Host access to `validationCache` **must** be externally synchronized

## See Also

[VK\_EXT\_validation\_cache](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_validation_cache.html), [VkAllocationCallbacks](https://docs.vulkan.org/refpages/latest/refpages/source/VkAllocationCallbacks.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html), [VkValidationCacheEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkValidationCacheEXT.html)
