[**VkRenderingAttachmentInfo**](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderingAttachmentInfo.html) — Structure specifying attachment information

The `VkRenderingAttachmentInfo` structure is defined as:

```c
// Provided by VK_VERSION_1_3
typedef struct VkRenderingAttachmentInfo {
    VkStructureType sType;
    const void* pNext;
    VkImageView imageView;
    VkImageLayout imageLayout;
    VkResolveModeFlagBits resolveMode;
    VkImageView resolveImageView;
    VkImageLayout resolveImageLayout;
    VkAttachmentLoadOp loadOp;
    VkAttachmentStoreOp storeOp;
    VkClearValue clearValue;
} VkRenderingAttachmentInfo;
```

```c
// Provided by VK_KHR_dynamic_rendering
// Equivalent to VkRenderingAttachmentInfo
typedef VkRenderingAttachmentInfo VkRenderingAttachmentInfoKHR;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `imageView` is the image view that will be used for rendering.
- `imageLayout` is the layout that `imageView` will be in during rendering.
- `resolveMode` is a [VkResolveModeFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkResolveModeFlagBits.html) value defining how data written to `imageView` will be resolved into `resolveImageView`.
- `resolveImageView` is an image view used to write resolved data at the end of rendering.
- `resolveImageLayout` is the layout that `resolveImageView` will be in during rendering.
- `loadOp` is a [VkAttachmentLoadOp](https://docs.vulkan.org/refpages/latest/refpages/source/VkAttachmentLoadOp.html) value defining the [load operation](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#renderpass-load-operations) for the attachment.
- `storeOp` is a [VkAttachmentStoreOp](https://docs.vulkan.org/refpages/latest/refpages/source/VkAttachmentStoreOp.html) value defining the [store operation](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#renderpass-store-operations) for the attachment.
- `clearValue` is a [VkClearValue](https://docs.vulkan.org/refpages/latest/refpages/source/VkClearValue.html) structure defining values used to clear `imageView` when `loadOp` is [VK\_ATTACHMENT\_LOAD\_OP\_CLEAR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAttachmentLoadOp.html).

## Description

Values in `imageView` are loaded and stored according to the values of `loadOp` and `storeOp`, within the render area for each device specified in [VkRenderingInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderingInfo.html). If `imageView` is [VK\_NULL\_HANDLE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NULL_HANDLE.html), and `resolveMode` is not [VK\_RESOLVE\_MODE\_EXTERNAL\_FORMAT\_DOWNSAMPLE\_BIT\_ANDROID](https://docs.vulkan.org/refpages/latest/refpages/source/VkResolveModeFlagBitsKHR.html), other members of this structure are ignored; writes to this attachment will be discarded, and no [load](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#renderpass-load-operations), [store](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#renderpass-store-operations), or [multisample resolve](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#renderpass-resolve-operations) operations will be performed.

If `resolveMode` is [VK\_RESOLVE\_MODE\_NONE](https://docs.vulkan.org/refpages/latest/refpages/source/VkResolveModeFlagBitsKHR.html), then `resolveImageView` is ignored. If `resolveMode` is not [VK\_RESOLVE\_MODE\_NONE](https://docs.vulkan.org/refpages/latest/refpages/source/VkResolveModeFlagBitsKHR.html), [multisampled rendering to single-sampled attachments](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#multisampled-render-to-single-sampled) is enabled, and `imageView` has a sample count of [VK\_SAMPLE\_COUNT\_1\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSampleCountFlagBits.html), `resolveImageView` **must** be [VK\_NULL\_HANDLE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NULL_HANDLE.html). Otherwise, `resolveImageView` **must** not be [VK\_NULL\_HANDLE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NULL_HANDLE.html).

If `resolveMode` is not [VK\_RESOLVE\_MODE\_NONE](https://docs.vulkan.org/refpages/latest/refpages/source/VkResolveModeFlagBitsKHR.html), a [render pass multisample resolve operation](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#renderpass-resolve-operations) is defined for the attachment subresource. If `resolveMode` is [VK\_RESOLVE\_MODE\_EXTERNAL\_FORMAT\_DOWNSAMPLE\_BIT\_ANDROID](https://docs.vulkan.org/refpages/latest/refpages/source/VkResolveModeFlagBitsKHR.html), and the [`nullColorAttachmentWithExternalFormatResolve`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#limits-nullColorAttachmentWithExternalFormatResolve) limit is [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html), values are only [poison](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#fundamentals-poison) once [load operations](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#renderpass-load-operations) have completed.

The contents of a resolve attachment within the render area become [poison](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#fundamentals-poison) at the time [vkCmdBeginCustomResolveEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdBeginCustomResolveEXT.html) is called if all of the following conditions are true:

- [VK\_RENDERING\_CUSTOM\_RESOLVE\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderingFlagBitsKHR.html) is set.
- The attachment sets `resolveMode` to [VK\_RESOLVE\_MODE\_CUSTOM\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkResolveModeFlagBitsKHR.html).

This affects color, depth, and stencil attachments. In addition, there is an implicit [store operation](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#renderpass-store-operations) of [VK\_ATTACHMENT\_STORE\_OP\_STORE](https://docs.vulkan.org/refpages/latest/refpages/source/VkAttachmentStoreOp.html) for these attachments.

> The resolve mode and store operation are independent; it is valid to write both resolved and unresolved values, and equally valid to discard the unresolved values while writing the resolved ones.

Store and resolve operations are only performed at the end of a render pass instance that does not specify the [VK\_RENDERING\_SUSPENDING\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderingFlagBitsKHR.html) flag. If the [VK\_RENDERING\_CUSTOM\_RESOLVE\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderingFlagBitsKHR.html) is specified and an attachment uses the [VK\_RESOLVE\_MODE\_CUSTOM\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkResolveModeFlagBitsKHR.html) resolve mode, the resolve attachment will only be written by draws recorded following a call to [vkCmdBeginCustomResolveEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdBeginCustomResolveEXT.html).

Load operations are only performed at the beginning of a render pass instance that does not specify the [VK\_RENDERING\_RESUMING\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderingFlagBitsKHR.html) flag.

Image contents at the end of a suspended render pass instance remain defined for access by a resuming render pass instance.

If the [`nullColorAttachmentWithExternalFormatResolve`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#limits-nullColorAttachmentWithExternalFormatResolve) limit is [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html), and `resolveMode` is [VK\_RESOLVE\_MODE\_EXTERNAL\_FORMAT\_DOWNSAMPLE\_BIT\_ANDROID](https://docs.vulkan.org/refpages/latest/refpages/source/VkResolveModeFlagBitsKHR.html), values in the color attachment will be loaded from the resolve attachment at the start of rendering, and **may** also be reloaded any time after a resolve occurs or the resolve attachment is written to; if this occurs it **must** happen-before any writes to the color attachment are performed which happen-after the resolve that triggers this. If any color component in the external format is subsampled, values will be read from the nearest sample in the image when they are loaded.

[View all valid usage rules](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderingAttachmentInfo.html#_description)

## See Also

[VK\_KHR\_dynamic\_rendering](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_dynamic_rendering.html), [VK\_VERSION\_1\_3](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_3.html), [VkAttachmentLoadOp](https://docs.vulkan.org/refpages/latest/refpages/source/VkAttachmentLoadOp.html), [VkAttachmentStoreOp](https://docs.vulkan.org/refpages/latest/refpages/source/VkAttachmentStoreOp.html), [VkClearValue](https://docs.vulkan.org/refpages/latest/refpages/source/VkClearValue.html), [VkImageLayout](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageLayout.html), [VkImageView](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageView.html), [VkRenderingInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderingInfo.html), [VkResolveModeFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkResolveModeFlagBits.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
