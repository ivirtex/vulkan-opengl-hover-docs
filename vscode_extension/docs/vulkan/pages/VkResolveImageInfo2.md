[**VkResolveImageInfo2**](https://docs.vulkan.org/refpages/latest/refpages/source/VkResolveImageInfo2.html) — Structure specifying parameters of resolve image command

The `VkResolveImageInfo2` structure is defined as:

```c
// Provided by VK_VERSION_1_3
typedef struct VkResolveImageInfo2 {
    VkStructureType sType;
    const void* pNext;
    VkImage srcImage;
    VkImageLayout srcImageLayout;
    VkImage dstImage;
    VkImageLayout dstImageLayout;
    uint32_t regionCount;
    const VkImageResolve2* pRegions;
} VkResolveImageInfo2;
```

```c
// Provided by VK_KHR_copy_commands2
// Equivalent to VkResolveImageInfo2
typedef VkResolveImageInfo2 VkResolveImageInfo2KHR;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `srcImage` is the source image.
- `srcImageLayout` is the layout of the source image subresources for the resolve.
- `dstImage` is the destination image.
- `dstImageLayout` is the layout of the destination image subresources for the resolve.
- `regionCount` is the number of regions to resolve.
- `pRegions` is a pointer to an array of [VkImageResolve2](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageResolve2.html) structures specifying the regions to resolve.

## Description

If the source format is a floating-point or normalized type, the resolve mode is chosen as implementation-dependent behavior, unless [VkResolveImageModeInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkResolveImageModeInfoKHR.html) is included in the `pNext` chain, in which case it is defined by [VkResolveImageModeInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkResolveImageModeInfoKHR.html)::`resolveMode`. If the resolve mode requires to calculate the result from multiple samples, such as by computing an average or weighted average of the samples, the values for each pixel are resolved with implementation-defined numerical precision.

If the [numeric format](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#formats-numericformat) of `srcImage` uses sRGB encoding and the resolve mode requires the implementation to convert the samples to floating-point to perform the calculations, the implementation **should** convert samples from nonlinear to linear before resolving the samples as described in the “sRGB EOTF” section of the [Khronos Data Format Specification](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#data-format). In this case, the implementation **must** convert the linear averaged value to nonlinear before writing the resolved result to `dstImage`. If the [`maintenance10`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-maintenance10) feature is enabled, whether a nonlinear to linear conversion happens for sRGB encoded resolve is controlled by [`resolveSrgbFormatAppliesTransferFunction`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#limits-resolveSrgbFormatAppliesTransferFunction). If [VkResolveImageModeInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkResolveImageModeInfoKHR.html) is included in the `pNext` chain, this default behavior **can** be overridden with [VK\_RESOLVE\_IMAGE\_SKIP\_TRANSFER\_FUNCTION\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkResolveImageFlagBitsKHR.html) or [VK\_RESOLVE\_IMAGE\_ENABLE\_TRANSFER\_FUNCTION\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkResolveImageFlagBitsKHR.html) flags.

If the source format is an integer type, a single sample’s value is selected for each pixel, unless [VkResolveImageModeInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkResolveImageModeInfoKHR.html) is included in the `pNext` chain, in which case it is defined by [VkResolveImageModeInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkResolveImageModeInfoKHR.html)::`resolveMode` or [VkResolveImageModeInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkResolveImageModeInfoKHR.html)::`stencilResolveMode` depending on which aspect is being resolved.

[View all valid usage rules](https://docs.vulkan.org/refpages/latest/refpages/source/VkResolveImageInfo2.html#_description)

## See Also

[VK\_KHR\_copy\_commands2](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_copy_commands2.html), [VK\_VERSION\_1\_3](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_3.html), [VkImage](https://docs.vulkan.org/refpages/latest/refpages/source/VkImage.html), [VkImageLayout](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageLayout.html), [VkImageResolve2](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageResolve2.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [vkCmdResolveImage2](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdResolveImage2.html), [vkCmdResolveImage2](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdResolveImage2.html)
