[**VkRenderingAttachmentFlagsInfoKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderingAttachmentFlagsInfoKHR.html) — Structure specifying flags extending a rendering attachment

To specify an attachment as an *input attachment* or to specify resolve operation flags, the `VkRenderingAttachmentFlagsInfoKHR` structure **can** be added to the `pNext` chain of [VkRenderingAttachmentInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderingAttachmentInfo.html).

The `VkRenderingAttachmentFlagsInfoKHR` structure is defined as:

```c
// Provided by VK_KHR_maintenance10
typedef struct VkRenderingAttachmentFlagsInfoKHR {
    VkStructureType sType;
    const void* pNext;
    VkRenderingAttachmentFlagsKHR flags;
} VkRenderingAttachmentFlagsInfoKHR;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `flags` is a bitmask of [VkRenderingAttachmentFlagsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderingAttachmentFlagsKHR.html).

### Valid Usage

- `flags` **must** not include [VK\_RENDERING\_ATTACHMENT\_INPUT\_ATTACHMENT\_FEEDBACK\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderingAttachmentFlagBitsKHR.html) if the [`dynamicRenderingLocalRead`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-dynamicRenderingLocalRead) feature is not enabled
- If `flags` includes [VK\_RENDERING\_ATTACHMENT\_RESOLVE\_SKIP\_TRANSFER\_FUNCTION\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderingAttachmentFlagBitsKHR.html), `flags` **must** not include [VK\_RENDERING\_ATTACHMENT\_RESOLVE\_ENABLE\_TRANSFER\_FUNCTION\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderingAttachmentFlagBitsKHR.html)
- If `flags` includes [VK\_RENDERING\_ATTACHMENT\_RESOLVE\_SKIP\_TRANSFER\_FUNCTION\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderingAttachmentFlagBitsKHR.html) or [VK\_RENDERING\_ATTACHMENT\_RESOLVE\_ENABLE\_TRANSFER\_FUNCTION\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderingAttachmentFlagBitsKHR.html), [`resolveSrgbFormatSupportsTransferFunctionControl`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#limits-resolveSrgbFormatSupportsTransferFunctionControl) **must** be [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html)

## See Also

[VK\_KHR\_maintenance10](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_maintenance10.html), [VkRenderingAttachmentFlagsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderingAttachmentFlagsKHR.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
