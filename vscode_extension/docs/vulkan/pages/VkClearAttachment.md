[**VkClearAttachment**](https://docs.vulkan.org/refpages/latest/refpages/source/VkClearAttachment.html) — Structure specifying a clear attachment

The `VkClearAttachment` structure is defined as:

```c
// Provided by VK_VERSION_1_0
typedef struct VkClearAttachment {
    VkImageAspectFlags aspectMask;
    uint32_t colorAttachment;
    VkClearValue clearValue;
} VkClearAttachment;
```

## Members

- `aspectMask` is a mask selecting the color, depth and/or stencil aspects of the attachment to be cleared.
- `colorAttachment` is only meaningful if [VK\_IMAGE\_ASPECT\_COLOR\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageAspectFlagBits.html) is set in `aspectMask`, in which case it is an index into the bound color attachments.
- `clearValue` is the color or depth/stencil value to clear the attachment to, as described in [Clear Values](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#clears-values) below.

### Valid Usage

- If `aspectMask` includes [VK\_IMAGE\_ASPECT\_COLOR\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageAspectFlagBits.html), it **must** not include [VK\_IMAGE\_ASPECT\_DEPTH\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageAspectFlagBits.html) or [VK\_IMAGE\_ASPECT\_STENCIL\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageAspectFlagBits.html)
- `aspectMask` **must** not include [VK\_IMAGE\_ASPECT\_METADATA\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageAspectFlagBits.html)
- `aspectMask` **must** not include `VK_IMAGE_ASPECT_PLANE_i_BIT` for any index *i*
- `aspectMask` **must** not include `VK_IMAGE_ASPECT_MEMORY_PLANE_i_BIT_EXT` for any index *i*

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VkClearValue](https://docs.vulkan.org/refpages/latest/refpages/source/VkClearValue.html), [VkImageAspectFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageAspectFlags.html), [vkCmdClearAttachments](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdClearAttachments.html)
