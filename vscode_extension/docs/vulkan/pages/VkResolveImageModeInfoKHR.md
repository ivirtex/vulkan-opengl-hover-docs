[**VkResolveImageModeInfoKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkResolveImageModeInfoKHR.html) — Structure specifying additional control for VkResolveImageInfo2

The `VkResolveImageModeInfoKHR` structure is defined as:

```c
// Provided by VK_KHR_maintenance10
typedef struct VkResolveImageModeInfoKHR {
    VkStructureType sType;
    const void* pNext;
    VkResolveImageFlagsKHR flags;
    VkResolveModeFlagBits resolveMode;
    VkResolveModeFlagBits stencilResolveMode;
} VkResolveImageModeInfoKHR;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `flags` is a bitmask of [VkResolveImageFlagBitsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkResolveImageFlagBitsKHR.html).
- `resolveMode` is a [VkResolveModeFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkResolveModeFlagBits.html) value defining how `srcImage` will be resolved into `dstImage` when resolving non-stencil values.
- `stencilResolveMode` is a [VkResolveModeFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkResolveModeFlagBits.html) value defining how `srcImage` will be resolved into `dstImage` when resolving stencil values.

### Valid Usage

- If `flags` includes [VK\_RESOLVE\_IMAGE\_SKIP\_TRANSFER\_FUNCTION\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkResolveImageFlagBitsKHR.html), `flags` **must** not include [VK\_RESOLVE\_IMAGE\_ENABLE\_TRANSFER\_FUNCTION\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkResolveImageFlagBitsKHR.html)
- If `flags` includes [VK\_RESOLVE\_IMAGE\_SKIP\_TRANSFER\_FUNCTION\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkResolveImageFlagBitsKHR.html) or [VK\_RESOLVE\_IMAGE\_ENABLE\_TRANSFER\_FUNCTION\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkResolveImageFlagBitsKHR.html), [`resolveSrgbFormatSupportsTransferFunctionControl`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#limits-resolveSrgbFormatSupportsTransferFunctionControl) **must** be [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html)
- If `flags` includes [VK\_RESOLVE\_IMAGE\_SKIP\_TRANSFER\_FUNCTION\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkResolveImageFlagBitsKHR.html) or [VK\_RESOLVE\_IMAGE\_ENABLE\_TRANSFER\_FUNCTION\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkResolveImageFlagBitsKHR.html), `resolveMode` **must** be equal to [VK\_RESOLVE\_MODE\_AVERAGE\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkResolveModeFlagBitsKHR.html)

## See Also

[VK\_KHR\_maintenance10](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_maintenance10.html), [VkResolveImageFlagsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkResolveImageFlagsKHR.html), [VkResolveModeFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkResolveModeFlagBits.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
