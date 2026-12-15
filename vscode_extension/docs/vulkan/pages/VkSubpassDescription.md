[**VkSubpassDescription**](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubpassDescription.html) — Structure specifying a subpass description

The `VkSubpassDescription` structure is defined as:

> This functionality is superseded by [VkSubpassDescription2](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#VkSubpassDescription2). See [Legacy Functionality](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#legacy-renderpass2) for more information.

```c
// Provided by VK_VERSION_1_0
typedef struct VkSubpassDescription {
    VkSubpassDescriptionFlags       flags;
    VkPipelineBindPoint             pipelineBindPoint;
    uint32_t                        inputAttachmentCount;
    const VkAttachmentReference*    pInputAttachments;
    uint32_t                        colorAttachmentCount;
    const VkAttachmentReference*    pColorAttachments;
    const VkAttachmentReference*    pResolveAttachments;
    const VkAttachmentReference*    pDepthStencilAttachment;
    uint32_t                        preserveAttachmentCount;
    const uint32_t*                 pPreserveAttachments;
} VkSubpassDescription;
```

## Members

- `flags` is a bitmask of [VkSubpassDescriptionFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubpassDescriptionFlagBits.html) specifying usage of the subpass.
- `pipelineBindPoint` is a [VkPipelineBindPoint](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineBindPoint.html) value specifying the pipeline type supported for this subpass.
- `inputAttachmentCount` is the number of input attachments.
- `pInputAttachments` is a pointer to an array of [VkAttachmentReference](https://docs.vulkan.org/refpages/latest/refpages/source/VkAttachmentReference.html) structures defining the input attachments for this subpass and their layouts.
- `colorAttachmentCount` is the number of color attachments.
- `pColorAttachments` is a pointer to an array of `colorAttachmentCount` [VkAttachmentReference](https://docs.vulkan.org/refpages/latest/refpages/source/VkAttachmentReference.html) structures defining the color attachments for this subpass and their layouts.
- `pResolveAttachments` is `NULL` or a pointer to an array of `colorAttachmentCount` [VkAttachmentReference](https://docs.vulkan.org/refpages/latest/refpages/source/VkAttachmentReference.html) structures defining the resolve attachments for this subpass and their layouts.
- `pDepthStencilAttachment` is a pointer to a [VkAttachmentReference](https://docs.vulkan.org/refpages/latest/refpages/source/VkAttachmentReference.html) structure specifying the depth/stencil attachment for this subpass and its layout.
- `preserveAttachmentCount` is the number of preserved attachments.
- `pPreserveAttachments` is a pointer to an array of `preserveAttachmentCount` render pass attachment indices identifying attachments that are not used by this subpass, but whose contents **must** be preserved throughout the subpass.

## Description

Each element of the `pInputAttachments` array corresponds to an input attachment index in a fragment shader, i.e. if a shader declares an image variable decorated with a `InputAttachmentIndex` value of **X**, then it uses the attachment provided in `pInputAttachments`\[**X**]. Input attachments **must** also be bound to the pipeline in a descriptor set. If the `attachment` member of any element of `pInputAttachments` is [VK\_ATTACHMENT\_UNUSED](https://docs.vulkan.org/refpages/latest/refpages/source/VK_ATTACHMENT_UNUSED.html), the application **must** not read from the corresponding input attachment index. Fragment shaders **can** use subpass input variables to access the contents of an input attachment at the fragment’s (xf,yf) framebuffer coordinates and layer. Input attachments **must** not be used by any subpasses within a render pass that enables [render pass transform](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#vertexpostproc-renderpass-transform).

Each element of the `pColorAttachments` array corresponds to an output location in the shader, i.e. if the shader declares an output variable decorated with a `Location` value of **X**, then it uses the attachment provided in `pColorAttachments`\[**X**]. If the `attachment` member of any element of `pColorAttachments` is [VK\_ATTACHMENT\_UNUSED](https://docs.vulkan.org/refpages/latest/refpages/source/VK_ATTACHMENT_UNUSED.html), or if [Color Write Enable](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#framebuffer-color-write-enable) has been disabled for the corresponding attachment index, then writes to the corresponding location by a fragment shader are discarded.

If `flags` does not include [VK\_SUBPASS\_DESCRIPTION\_CUSTOM\_RESOLVE\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubpassDescriptionFlagBits.html), and if `pResolveAttachments` is not `NULL`, each of its elements corresponds to a color attachment (the element in `pColorAttachments` at the same index), and a [multisample resolve operation](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#renderpass-resolve-operations) is defined for each attachment unless the resolve attachment index is [VK\_ATTACHMENT\_UNUSED](https://docs.vulkan.org/refpages/latest/refpages/source/VK_ATTACHMENT_UNUSED.html).

Similarly, if `flags` does not include [VK\_SUBPASS\_DESCRIPTION\_CUSTOM\_RESOLVE\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubpassDescriptionFlagBits.html), and [VkSubpassDescriptionDepthStencilResolve](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubpassDescriptionDepthStencilResolve.html)::`pDepthStencilResolveAttachment` is not `NULL` and does not have the value [VK\_ATTACHMENT\_UNUSED](https://docs.vulkan.org/refpages/latest/refpages/source/VK_ATTACHMENT_UNUSED.html), it corresponds to the depth/stencil attachment in `pDepthStencilAttachment`, and [multisample resolve operations](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#renderpass-resolve-operations) for depth and stencil are defined by [VkSubpassDescriptionDepthStencilResolve](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubpassDescriptionDepthStencilResolve.html)::`depthResolveMode` and [VkSubpassDescriptionDepthStencilResolve](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubpassDescriptionDepthStencilResolve.html)::`stencilResolveMode`, respectively. If [VkSubpassDescriptionDepthStencilResolve](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubpassDescriptionDepthStencilResolve.html)::`depthResolveMode` is [VK\_RESOLVE\_MODE\_NONE](https://docs.vulkan.org/refpages/latest/refpages/source/VkResolveModeFlagBitsKHR.html) or the `pDepthStencilResolveAttachment` does not have a depth aspect, no resolve operation is performed for the depth attachment. If [VkSubpassDescriptionDepthStencilResolve](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubpassDescriptionDepthStencilResolve.html)::`stencilResolveMode` is [VK\_RESOLVE\_MODE\_NONE](https://docs.vulkan.org/refpages/latest/refpages/source/VkResolveModeFlagBitsKHR.html) or the `pDepthStencilResolveAttachment` does not have a stencil aspect, no resolve operation is performed for the stencil attachment.

If the image subresource range referenced by the depth/stencil attachment is created with [VK\_IMAGE\_CREATE\_SAMPLE\_LOCATIONS\_COMPATIBLE\_DEPTH\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateFlagBits.html), then the [multisample resolve operation](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#renderpass-resolve-operations) uses the sample locations state specified in the `sampleLocationsInfo` member of the element of the `VkRenderPassSampleLocationsBeginInfoEXT`::`pPostSubpassSampleLocations` for the subpass.

If `pDepthStencilAttachment` is `NULL`, or if its attachment index is [VK\_ATTACHMENT\_UNUSED](https://docs.vulkan.org/refpages/latest/refpages/source/VK_ATTACHMENT_UNUSED.html), it indicates that no depth/stencil attachment will be used in the subpass.

Following this call, if the [`customResolve`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-customResolve) feature is enabled the fragment area **may** be reduced to (1,1) if a fragment density map is attached to the render pass. If this occurs, reads of input attachments **may** return the value for the original larger fragment containing the smaller fragment or use the new fragment area.

The contents of an attachment within the render area become [poison](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#fundamentals-poison) at the start of a subpass **S** if all of the following conditions are true:

- The attachment is used as a color, depth/stencil, or resolve attachment in any subpass in the render pass.
- There is a subpass **S1** that uses or preserves the attachment, and a subpass dependency from **S1** to **S**.
- The attachment is not used or preserved in subpass **S**.

In addition, the contents of an attachment within the render area become [poison](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#fundamentals-poison) at the start of a subpass **S** if all of the following conditions are true:

- [VK\_SUBPASS\_DESCRIPTION\_CUSTOM\_RESOLVE\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubpassDescriptionFlagBits.html) is set.
- The attachment is used as a color or depth/stencil attachment in the subpass.

For color attachments, this operation will be performed in the [VK\_PIPELINE\_STAGE\_COLOR\_ATTACHMENT\_OUTPUT\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits.html) pipeline stage, with any image accesses performed via [VK\_ACCESS\_INPUT\_ATTACHMENT\_READ\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits.html), [VK\_ACCESS\_COLOR\_ATTACHMENT\_READ\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits.html), and [VK\_ACCESS\_COLOR\_ATTACHMENT\_WRITE\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits.html). For depth/stencil attachments, this operation **may** be performed in either the [VK\_PIPELINE\_STAGE\_EARLY\_FRAGMENT\_TESTS\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits.html) or [VK\_PIPELINE\_STAGE\_LATE\_FRAGMENT\_TESTS\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits.html) pipeline stage, with any image accesses performed via [VK\_ACCESS\_INPUT\_ATTACHMENT\_READ\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits.html), [VK\_ACCESS\_DEPTH\_STENCIL\_ATTACHMENT\_READ\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits.html), and [VK\_ACCESS\_DEPTH\_STENCIL\_ATTACHMENT\_WRITE\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits.html).

Once the contents of an attachment become [poison](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#fundamentals-poison) in subpass **S**, they remain [poison](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#fundamentals-poison) for subpasses in subpass dependency chains starting with subpass **S** until they are written again. However, they remain valid for subpasses in other subpass dependency chains starting with subpass **S1** if all subpasses in each chain use or preserve the attachment.

> If a subpass has multiple dependency chains where some of the chains preserve the attachment, and others do not, the contents of the attachment are [poison](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#fundamentals-poison) for that subpass.

[View all valid usage rules](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubpassDescription.html#_description)

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VkAttachmentReference](https://docs.vulkan.org/refpages/latest/refpages/source/VkAttachmentReference.html), [VkPipelineBindPoint](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineBindPoint.html), [VkRenderPassCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderPassCreateInfo.html), [VkSubpassDescriptionFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkSubpassDescriptionFlags.html)
