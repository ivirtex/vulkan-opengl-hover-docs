[**VkRenderingAreaInfo**](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderingAreaInfo.html) — Structure describing rendering area granularity query info

The `VkRenderingAreaInfo` structure is defined as:

```c
// Provided by VK_VERSION_1_4
typedef struct VkRenderingAreaInfo {
    VkStructureType sType;
    const void* pNext;
    uint32_t viewMask;
    uint32_t colorAttachmentCount;
    const VkFormat* pColorAttachmentFormats;
    VkFormat depthAttachmentFormat;
    VkFormat stencilAttachmentFormat;
} VkRenderingAreaInfo;
```

```c
// Provided by VK_KHR_maintenance5
// Equivalent to VkRenderingAreaInfo
typedef VkRenderingAreaInfo VkRenderingAreaInfoKHR;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `viewMask` is the viewMask used for rendering.
- `colorAttachmentCount` is the number of entries in `pColorAttachmentFormats`.
- `pColorAttachmentFormats` is a pointer to an array of [VkFormat](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html) values defining the format of color attachments used in the render pass instance.
- `depthAttachmentFormat` is a [VkFormat](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html) value defining the format of the depth attachment used in the render pass instance.
- `stencilAttachmentFormat` is a [VkFormat](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html) value defining the format of the stencil attachment used in the render pass instance.

## See Also

[VK\_KHR\_maintenance5](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_maintenance5.html), [VK\_VERSION\_1\_4](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_4.html), [VkFormat](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormat.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [vkGetRenderingAreaGranularity](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetRenderingAreaGranularity.html), [vkGetRenderingAreaGranularity](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetRenderingAreaGranularity.html)
