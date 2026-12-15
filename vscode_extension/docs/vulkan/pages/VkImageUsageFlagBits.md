[**VkImageUsageFlagBits**](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageUsageFlagBits.html) — Bitmask specifying intended usage of an image

Bits which **can** be set in

- [VkImageViewUsageCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageViewUsageCreateInfo.html)::`usage`
- [VkImageStencilUsageCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageStencilUsageCreateInfo.html)::`stencilUsage`
- [VkImageCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateInfo.html)::`usage`

specify intended usage of an image, and are:

```c
// Provided by VK_VERSION_1_0
typedef enum VkImageUsageFlagBits {
    VK_IMAGE_USAGE_TRANSFER_SRC_BIT = 0x00000001,
    VK_IMAGE_USAGE_TRANSFER_DST_BIT = 0x00000002,
    VK_IMAGE_USAGE_SAMPLED_BIT = 0x00000004,
    VK_IMAGE_USAGE_STORAGE_BIT = 0x00000008,
    VK_IMAGE_USAGE_COLOR_ATTACHMENT_BIT = 0x00000010,
    VK_IMAGE_USAGE_DEPTH_STENCIL_ATTACHMENT_BIT = 0x00000020,
    VK_IMAGE_USAGE_TRANSIENT_ATTACHMENT_BIT = 0x00000040,
    VK_IMAGE_USAGE_INPUT_ATTACHMENT_BIT = 0x00000080,
  // Provided by VK_VERSION_1_4
    VK_IMAGE_USAGE_HOST_TRANSFER_BIT = 0x00400000,
  // Provided by VK_KHR_video_decode_queue
    VK_IMAGE_USAGE_VIDEO_DECODE_DST_BIT_KHR = 0x00000400,
  // Provided by VK_KHR_video_decode_queue
    VK_IMAGE_USAGE_VIDEO_DECODE_SRC_BIT_KHR = 0x00000800,
  // Provided by VK_KHR_video_decode_queue
    VK_IMAGE_USAGE_VIDEO_DECODE_DPB_BIT_KHR = 0x00001000,
  // Provided by VK_EXT_fragment_density_map
    VK_IMAGE_USAGE_FRAGMENT_DENSITY_MAP_BIT_EXT = 0x00000200,
  // Provided by VK_KHR_fragment_shading_rate
    VK_IMAGE_USAGE_FRAGMENT_SHADING_RATE_ATTACHMENT_BIT_KHR = 0x00000100,
  // Provided by VK_KHR_video_encode_queue
    VK_IMAGE_USAGE_VIDEO_ENCODE_DST_BIT_KHR = 0x00002000,
  // Provided by VK_KHR_video_encode_queue
    VK_IMAGE_USAGE_VIDEO_ENCODE_SRC_BIT_KHR = 0x00004000,
  // Provided by VK_KHR_video_encode_queue
    VK_IMAGE_USAGE_VIDEO_ENCODE_DPB_BIT_KHR = 0x00008000,
  // Provided by VK_EXT_attachment_feedback_loop_layout
    VK_IMAGE_USAGE_ATTACHMENT_FEEDBACK_LOOP_BIT_EXT = 0x00080000,
  // Provided by VK_HUAWEI_invocation_mask
    VK_IMAGE_USAGE_INVOCATION_MASK_BIT_HUAWEI = 0x00040000,
  // Provided by VK_QCOM_image_processing
    VK_IMAGE_USAGE_SAMPLE_WEIGHT_BIT_QCOM = 0x00100000,
  // Provided by VK_QCOM_image_processing
    VK_IMAGE_USAGE_SAMPLE_BLOCK_MATCH_BIT_QCOM = 0x00200000,
  // Provided by VK_ARM_tensors
    VK_IMAGE_USAGE_TENSOR_ALIASING_BIT_ARM = 0x00800000,
  // Provided by VK_QCOM_tile_memory_heap
    VK_IMAGE_USAGE_TILE_MEMORY_BIT_QCOM = 0x08000000,
  // Provided by VK_KHR_video_encode_quantization_map
    VK_IMAGE_USAGE_VIDEO_ENCODE_QUANTIZATION_DELTA_MAP_BIT_KHR = 0x02000000,
  // Provided by VK_KHR_video_encode_quantization_map
    VK_IMAGE_USAGE_VIDEO_ENCODE_EMPHASIS_MAP_BIT_KHR = 0x04000000,
  // Provided by VK_NV_shading_rate_image
    VK_IMAGE_USAGE_SHADING_RATE_IMAGE_BIT_NV = VK_IMAGE_USAGE_FRAGMENT_SHADING_RATE_ATTACHMENT_BIT_KHR,
  // Provided by VK_EXT_host_image_copy
    VK_IMAGE_USAGE_HOST_TRANSFER_BIT_EXT = VK_IMAGE_USAGE_HOST_TRANSFER_BIT,
} VkImageUsageFlagBits;
```

## Description

- [VK\_IMAGE\_USAGE\_TRANSFER\_SRC\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageUsageFlagBits.html) specifies that the image **can** be used as the source of a transfer command.
- [VK\_IMAGE\_USAGE\_TRANSFER\_DST\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageUsageFlagBits.html) specifies that the image **can** be used as the destination of a transfer command.
- [VK\_IMAGE\_USAGE\_SAMPLED\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageUsageFlagBits.html) specifies that the image **can** be used to create a `VkImageView` suitable for occupying a `VkDescriptorSet` slot either of type [VK\_DESCRIPTOR\_TYPE\_SAMPLED\_IMAGE](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorType.html) or [VK\_DESCRIPTOR\_TYPE\_COMBINED\_IMAGE\_SAMPLER](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorType.html), and be sampled by a shader.
- [VK\_IMAGE\_USAGE\_STORAGE\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageUsageFlagBits.html) specifies that the image **can** be used to create a `VkImageView` suitable for occupying a `VkDescriptorSet` slot of type [VK\_DESCRIPTOR\_TYPE\_STORAGE\_IMAGE](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorType.html).
- [VK\_IMAGE\_USAGE\_COLOR\_ATTACHMENT\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageUsageFlagBits.html) specifies that the image **can** be used to create a `VkImageView` suitable for use as a color or resolve attachment in a `VkFramebuffer`.
- [VK\_IMAGE\_USAGE\_DEPTH\_STENCIL\_ATTACHMENT\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageUsageFlagBits.html) specifies that the image **can** be used to create a `VkImageView` suitable for use as a depth/stencil or depth/stencil resolve attachment in a `VkFramebuffer`.
- [VK\_IMAGE\_USAGE\_TRANSIENT\_ATTACHMENT\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageUsageFlagBits.html) specifies that implementations **may** support using [memory allocations](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#memory) with the [VK\_MEMORY\_PROPERTY\_LAZILY\_ALLOCATED\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryPropertyFlagBits.html) to back an image with this usage. This bit **can** be set for any image that **can** be used to create a `VkImageView` suitable for use as a color, resolve, depth/stencil, or input attachment.
- [VK\_IMAGE\_USAGE\_INPUT\_ATTACHMENT\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageUsageFlagBits.html) specifies that the image **can** be used to create a `VkImageView` suitable for occupying a `VkDescriptorSet` slot of type [VK\_DESCRIPTOR\_TYPE\_INPUT\_ATTACHMENT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorType.html); be read from a shader as an input attachment; and be used as an input attachment in a framebuffer.
- [VK\_IMAGE\_USAGE\_FRAGMENT\_DENSITY\_MAP\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageUsageFlagBits.html) specifies that the image **can** be used to create a `VkImageView` suitable for use as a [fragment density map image](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#fragmentdensitymapops).
- [VK\_IMAGE\_USAGE\_FRAGMENT\_SHADING\_RATE\_ATTACHMENT\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageUsageFlagBits.html) specifies that the image **can** be used to create a `VkImageView` suitable for use as a [fragment shading rate attachment](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#primsrast-fragment-shading-rate-attachment) or [shading rate image](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#primsrast-shading-rate-image)
- [VK\_IMAGE\_USAGE\_VIDEO\_DECODE\_DST\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageUsageFlagBits.html) specifies that the image **can** be used as a [decode output picture](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#decode-output-picture) in a [video decode operation](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#video-decode-operations).
- [VK\_IMAGE\_USAGE\_VIDEO\_DECODE\_SRC\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageUsageFlagBits.html) is reserved for future use.
- [VK\_IMAGE\_USAGE\_VIDEO\_DECODE\_DPB\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageUsageFlagBits.html) specifies that the image **can** be used as an output [reconstructed picture](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#reconstructed-picture) or an input [reference picture](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#reference-picture) in a [video decode operation](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#video-decode-operations).
- [VK\_IMAGE\_USAGE\_VIDEO\_ENCODE\_DST\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageUsageFlagBits.html) is reserved for future use.
- [VK\_IMAGE\_USAGE\_VIDEO\_ENCODE\_SRC\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageUsageFlagBits.html) specifies that the image **can** be used as an [encode input picture](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-input-picture) or as a [downsampled picture](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-downsampled-picture) in a [video encode operation](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#video-encode-operations).
- [VK\_IMAGE\_USAGE\_VIDEO\_ENCODE\_DPB\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageUsageFlagBits.html) specifies that the image **can** be used as an output [reconstructed picture](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#reconstructed-picture) or an input [reference picture](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#reference-picture) in a [video encode operation](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#video-encode-operations).
- [VK\_IMAGE\_USAGE\_ATTACHMENT\_FEEDBACK\_LOOP\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageUsageFlagBits.html) specifies that the image **can** be used as a color or depth/stencil attachment with [feedback loop enabled](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#renderpass-feedbackloop).
- [VK\_IMAGE\_USAGE\_SAMPLE\_WEIGHT\_BIT\_QCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageUsageFlagBits.html) specifies that the image **can** be used as a weight image in [weight image sampling operations](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#textures-weightimage).
- [VK\_IMAGE\_USAGE\_SAMPLE\_BLOCK\_MATCH\_BIT\_QCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageUsageFlagBits.html) specifies that the image **can** be used in [block matching operations](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#textures-blockmatch).
- [VK\_IMAGE\_USAGE\_TILE\_MEMORY\_BIT\_QCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageUsageFlagBits.html) specifies that the image **can** be bound to `VkDeviceMemory` allocated from a [VkMemoryHeap](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryHeap.html) with the [VK\_MEMORY\_HEAP\_TILE\_MEMORY\_BIT\_QCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryHeapFlagBits.html) property.
- [VK\_IMAGE\_USAGE\_HOST\_TRANSFER\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageUsageFlagBits.html) specifies that the image **can** be used with host copy commands and host layout transitions.
- [VK\_IMAGE\_USAGE\_VIDEO\_ENCODE\_QUANTIZATION\_DELTA\_MAP\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageUsageFlagBits.html) specifies that the image **can** be used as a [quantization delta map](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-quantization-delta-map) in a [video encode operation](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#video-encode-operations).
- [VK\_IMAGE\_USAGE\_VIDEO\_ENCODE\_EMPHASIS\_MAP\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageUsageFlagBits.html) specifies that the image **can** be used as an [emphasis map](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-emphasis-map) in a [video encode operation](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#video-encode-operations).
- [VK\_IMAGE\_USAGE\_TENSOR\_ALIASING\_BIT\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageUsageFlagBits.html) specifies that the image **can** be transitioned to the [VK\_IMAGE\_LAYOUT\_TENSOR\_ALIASING\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageLayout.html) layout. See [https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#resources-memory-aliasing](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#resources-memory-aliasing) for a complete set of rules for tensor/image aliasing.

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VkImageUsageFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageUsageFlags.html)
