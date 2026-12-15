[**VkRenderingInfo**](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderingInfo.html) — Structure specifying render pass instance begin info

The `VkRenderingInfo` structure is defined as:

```c
// Provided by VK_VERSION_1_3
typedef struct VkRenderingInfo {
    VkStructureType sType;
    const void* pNext;
    VkRenderingFlags flags;
    VkRect2D renderArea;
    uint32_t layerCount;
    uint32_t viewMask;
    uint32_t colorAttachmentCount;
    const VkRenderingAttachmentInfo* pColorAttachments;
    const VkRenderingAttachmentInfo* pDepthAttachment;
    const VkRenderingAttachmentInfo* pStencilAttachment;
} VkRenderingInfo;
```

```c
// Provided by VK_KHR_dynamic_rendering, VK_QCOM_tile_properties with VK_KHR_dynamic_rendering or VK_VERSION_1_3
// Equivalent to VkRenderingInfo
typedef VkRenderingInfo VkRenderingInfoKHR;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `flags` is a bitmask of [VkRenderingFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderingFlagBits.html).
- `renderArea` is the render area that is affected by the render pass instance.
- `layerCount` is the number of layers rendered to in each attachment when `viewMask` is `0`.
- `viewMask` is a bitfield of view indices describing which views are active during rendering, when it is not `0`.
- `colorAttachmentCount` is the number of elements in `pColorAttachments`.
- `pColorAttachments` is a pointer to an array of `colorAttachmentCount` [VkRenderingAttachmentInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderingAttachmentInfo.html) structures describing any color attachments used.
- `pDepthAttachment` is a pointer to a [VkRenderingAttachmentInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderingAttachmentInfo.html) structure describing a depth attachment.
- `pStencilAttachment` is a pointer to a [VkRenderingAttachmentInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderingAttachmentInfo.html) structure describing a stencil attachment.

## Description

If `viewMask` is not `0`, multiview is enabled.

If there is an instance of [VkDeviceGroupRenderPassBeginInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceGroupRenderPassBeginInfo.html) included in the `pNext` chain and its `deviceRenderAreaCount` member is not `0`, then `renderArea` is ignored, and the render area is defined per-device by that structure.

If multiview is enabled, and the [`multiviewPerViewRenderAreas`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-multiviewPerViewRenderAreas) feature is enabled, and there is an instance of [VkMultiviewPerViewRenderAreasRenderPassBeginInfoQCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkMultiviewPerViewRenderAreasRenderPassBeginInfoQCOM.html) included in the `pNext` chain with `perViewRenderAreaCount` not equal to `0`, then the elements of [VkMultiviewPerViewRenderAreasRenderPassBeginInfoQCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkMultiviewPerViewRenderAreasRenderPassBeginInfoQCOM.html)::`pPerViewRenderAreas` override `renderArea` and define a render area for each view. In this case, `renderArea` **must** be an area at least as large as the union of all the per-view render areas.

Each element of the `pColorAttachments` array corresponds to an output location in the shader, i.e. if the shader declares an output variable decorated with a `Location` value of **X**, then it uses the attachment provided in `pColorAttachments`\[**X**]. If the `imageView` member of any element of `pColorAttachments` is [VK\_NULL\_HANDLE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NULL_HANDLE.html), and `resolveMode` is not [VK\_RESOLVE\_MODE\_EXTERNAL\_FORMAT\_DOWNSAMPLE\_BIT\_ANDROID](https://docs.vulkan.org/refpages/latest/refpages/source/VkResolveModeFlagBitsKHR.html), writes to the corresponding location by a fragment are discarded.

The `aspectMask` of any image view specified for `pDepthAttachment` or `pStencilAttachment` is ignored. Instead, depth attachments are automatically treated as if [VK\_IMAGE\_ASPECT\_DEPTH\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageAspectFlagBits.html) was specified for their aspect masks, and stencil attachments are automatically treated as if [VK\_IMAGE\_ASPECT\_STENCIL\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageAspectFlagBits.html) was specified for their aspect masks.

[View all valid usage rules](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderingInfo.html#_description)

## See Also

[VK\_KHR\_dynamic\_rendering](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_dynamic_rendering.html), [VK\_QCOM\_tile\_properties](https://docs.vulkan.org/refpages/latest/refpages/source/VK_QCOM_tile_properties.html), [VK\_VERSION\_1\_3](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_3.html), [VkRect2D](https://docs.vulkan.org/refpages/latest/refpages/source/VkRect2D.html), [VkRenderingAttachmentInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderingAttachmentInfo.html), [VkRenderingFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderingFlags.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [vkCmdBeginRendering](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdBeginRendering.html), [vkCmdBeginRendering](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdBeginRendering.html), [vkGetDynamicRenderingTilePropertiesQCOM](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetDynamicRenderingTilePropertiesQCOM.html)
