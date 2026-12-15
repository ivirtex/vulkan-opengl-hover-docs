[**VkRenderingAttachmentFlagBitsKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderingAttachmentFlagBitsKHR.html) — Bitmask specifying additional properties of a rendering attachment

Bits which **can** be set in [VkRenderingAttachmentFlagsInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderingAttachmentFlagsInfoKHR.html)::`flags`, describing additional properties of a rendering attachment, are:

```c
// Provided by VK_KHR_maintenance10
typedef enum VkRenderingAttachmentFlagBitsKHR {
  // Provided by VK_KHR_maintenance10 with (VK_VERSION_1_4 or VK_KHR_dynamic_rendering_local_read) and (VK_VERSION_1_3 or VK_KHR_dynamic_rendering)
    VK_RENDERING_ATTACHMENT_INPUT_ATTACHMENT_FEEDBACK_BIT_KHR = 0x00000001,
  // Provided by VK_KHR_maintenance10 with VK_VERSION_1_3 or VK_KHR_dynamic_rendering
    VK_RENDERING_ATTACHMENT_RESOLVE_SKIP_TRANSFER_FUNCTION_BIT_KHR = 0x00000002,
  // Provided by VK_KHR_maintenance10 with VK_VERSION_1_3 or VK_KHR_dynamic_rendering
    VK_RENDERING_ATTACHMENT_RESOLVE_ENABLE_TRANSFER_FUNCTION_BIT_KHR = 0x00000004,
} VkRenderingAttachmentFlagBitsKHR;
```

## Description

- [VK\_RENDERING\_ATTACHMENT\_INPUT\_ATTACHMENT\_FEEDBACK\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderingAttachmentFlagBitsKHR.html) specifies that the attachment **can** be used concurrently as both an input attachment and a write-only attachment during the render pass, creating a feedback loop while processing a fragment, and without a [VK\_DEPENDENCY\_BY\_REGION\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDependencyFlagBits.html) barrier separating the write attachment and input attachment usage. Using this flag does not remove the general requirement to use a [VK\_DEPENDENCY\_BY\_REGION\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDependencyFlagBits.html) barrier to resolve hazards when two different fragments access a particular attachment region, where one of them performs an attachment write, and a subsequent fragment performs an input attachment read. If [VK\_RENDERING\_LOCAL\_READ\_CONCURRENT\_ACCESS\_CONTROL\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderingFlagBitsKHR.html) is specified in the rendering info, this flag **must** be set for an attachment to be used concurrently as an input attachment and a write attachment in this manner. If [VK\_RENDERING\_LOCAL\_READ\_CONCURRENT\_ACCESS\_CONTROL\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderingFlagBitsKHR.html) is not specified in the rendering info, this flag is implied to be set for any attachment which has a combination of image layouts and image view usage flags which support input attachment usage.
- [VK\_RENDERING\_ATTACHMENT\_RESOLVE\_SKIP\_TRANSFER\_FUNCTION\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderingAttachmentFlagBitsKHR.html) specifies that resolve operations happening to an sRGB encoded attachment **must** not convert samples from nonlinear to linear before averaging.
- [VK\_RENDERING\_ATTACHMENT\_RESOLVE\_ENABLE\_TRANSFER\_FUNCTION\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderingAttachmentFlagBitsKHR.html) specifies that resolve operations happening to an sRGB encoded attachment **must** convert samples from nonlinear to linear before averaging.

> [VK\_RENDERING\_ATTACHMENT\_INPUT\_ATTACHMENT\_FEEDBACK\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderingAttachmentFlagBitsKHR.html) is intended to give implementations similar information as a subpass where an attachment could be used as both a color attachment and input attachment. Some implementations require extra work to make this scenario work beyond just considering the image layouts. Implementations which have no such considerations may treat this flag as a noop. The primary use case for this flag is to enable feedback loops inside a single shader.
>
> Applications are encouraged to use [VK\_RENDERING\_LOCAL\_READ\_CONCURRENT\_ACCESS\_CONTROL\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderingFlagBitsKHR.html) if [`maintenance10`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-maintenance10) is available and they use feedback loops with [VK\_KHR\_dynamic\_rendering\_local\_read](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_dynamic_rendering_local_read.html). Feedback loops are still allowed when not using the rendering flag, but the performance implication was an oversight in the original definition of [VK\_KHR\_dynamic\_rendering\_local\_read](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_dynamic_rendering_local_read.html).

> In some scenarios, resolving sRGB in nonlinear space instead of the expected linear space can improve perceptual aliasing at the cost of inaccurate color blending.

## See Also

[VK\_KHR\_maintenance10](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_maintenance10.html), [VkRenderingAttachmentFlagsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderingAttachmentFlagsKHR.html)
