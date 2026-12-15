[**VkMemoryBarrierAccessFlags3KHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryBarrierAccessFlags3KHR.html) — Structure specifying additional access flags

The `VkMemoryBarrierAccessFlags3KHR` structure is defined as:

```c
// Provided by VK_KHR_maintenance8
typedef struct VkMemoryBarrierAccessFlags3KHR {
    VkStructureType sType;
    const void* pNext;
    VkAccessFlags3KHR srcAccessMask3;
    VkAccessFlags3KHR dstAccessMask3;
} VkMemoryBarrierAccessFlags3KHR;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `srcAccessMask3` is a [VkAccessFlags3KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlags3KHR.html) mask of access flags to be included in the [first access scope](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-dependencies-access-scopes).
- `dstAccessMask3` is a [VkAccessFlags3KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlags3KHR.html) mask of access flags to be included in the [second access scope](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-dependencies-access-scopes).

## See Also

[VK\_KHR\_maintenance8](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_maintenance8.html), [VkAccessFlags3KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlags3KHR.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
