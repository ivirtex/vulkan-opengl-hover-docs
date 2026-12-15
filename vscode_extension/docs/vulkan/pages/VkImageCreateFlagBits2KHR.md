[**VkImageCreateFlagBits2KHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateFlagBits2KHR.html) — Bitmask specifying additional parameters of an image

Bits which **can** be set in [VkImageCreateFlags2CreateInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateFlags2CreateInfoKHR.html)::`flags`, specifying additional parameters of an image, are:

```c
// Provided by VK_KHR_extended_flags
// Flag bits for VkImageCreateFlagBits2KHR
typedef VkFlags64 VkImageCreateFlagBits2KHR;
static const VkImageCreateFlagBits2KHR VK_IMAGE_CREATE_2_SPARSE_BINDING_BIT_KHR = 0x00000001ULL;
static const VkImageCreateFlagBits2KHR VK_IMAGE_CREATE_2_SPARSE_RESIDENCY_BIT_KHR = 0x00000002ULL;
static const VkImageCreateFlagBits2KHR VK_IMAGE_CREATE_2_SPARSE_ALIASED_BIT_KHR = 0x00000004ULL;
static const VkImageCreateFlagBits2KHR VK_IMAGE_CREATE_2_MUTABLE_FORMAT_BIT_KHR = 0x00000008ULL;
static const VkImageCreateFlagBits2KHR VK_IMAGE_CREATE_2_CUBE_COMPATIBLE_BIT_KHR = 0x00000010ULL;
// Provided by VK_KHR_extended_flags with VK_KHR_maintenance11
static const VkImageCreateFlagBits2KHR VK_IMAGE_CREATE_2_ALIAS_SINGLE_LAYER_DESCRIPTOR_BIT_KHR = 0x00400000ULL;
// Provided by VK_VERSION_1_0 with VK_KHR_extended_flags
static const VkImageCreateFlagBits2KHR VK_IMAGE_CREATE_2_2D_ARRAY_COMPATIBLE_BIT_KHR = 0x00000020ULL;
// Provided by VK_VERSION_1_0 with VK_KHR_extended_flags
static const VkImageCreateFlagBits2KHR VK_IMAGE_CREATE_2_SPLIT_INSTANCE_BIND_REGIONS_BIT_KHR = 0x00000040ULL;
// Provided by VK_VERSION_1_0 with VK_KHR_extended_flags
static const VkImageCreateFlagBits2KHR VK_IMAGE_CREATE_2_BLOCK_TEXEL_VIEW_COMPATIBLE_BIT_KHR = 0x00000080ULL;
// Provided by VK_VERSION_1_0 with VK_KHR_extended_flags
static const VkImageCreateFlagBits2KHR VK_IMAGE_CREATE_2_EXTENDED_USAGE_BIT_KHR = 0x00000100ULL;
// Provided by VK_VERSION_1_0 with VK_KHR_extended_flags
static const VkImageCreateFlagBits2KHR VK_IMAGE_CREATE_2_DISJOINT_BIT_KHR = 0x00000200ULL;
// Provided by VK_VERSION_1_0 with VK_KHR_extended_flags
static const VkImageCreateFlagBits2KHR VK_IMAGE_CREATE_2_ALIAS_BIT_KHR = 0x00000400ULL;
// Provided by VK_VERSION_1_0 with VK_KHR_extended_flags
static const VkImageCreateFlagBits2KHR VK_IMAGE_CREATE_2_PROTECTED_BIT_KHR = 0x00000800ULL;
// Provided by VK_KHR_extended_flags with VK_EXT_sample_locations
static const VkImageCreateFlagBits2KHR VK_IMAGE_CREATE_2_SAMPLE_LOCATIONS_COMPATIBLE_DEPTH_BIT_EXT = 0x00001000ULL;
// Provided by VK_KHR_extended_flags with VK_NV_corner_sampled_image
static const VkImageCreateFlagBits2KHR VK_IMAGE_CREATE_2_CORNER_SAMPLED_BIT_NV = 0x00002000ULL;
// Provided by VK_KHR_extended_flags with VK_EXT_fragment_density_map
static const VkImageCreateFlagBits2KHR VK_IMAGE_CREATE_2_SUBSAMPLED_BIT_EXT = 0x00004000ULL;
// Provided by VK_KHR_extended_flags with VK_EXT_fragment_density_map_offset
static const VkImageCreateFlagBits2KHR VK_IMAGE_CREATE_2_FRAGMENT_DENSITY_MAP_OFFSET_BIT_EXT = 0x00008000ULL;
// Provided by VK_KHR_extended_flags with VK_EXT_descriptor_buffer
static const VkImageCreateFlagBits2KHR VK_IMAGE_CREATE_2_DESCRIPTOR_BUFFER_CAPTURE_REPLAY_BIT_EXT = 0x00010000ULL;
// Provided by VK_KHR_extended_flags with VK_EXT_image_2d_view_of_3d
static const VkImageCreateFlagBits2KHR VK_IMAGE_CREATE_2_2D_VIEW_COMPATIBLE_BIT_EXT = 0x00020000ULL;
// Provided by VK_KHR_extended_flags with VK_EXT_multisampled_render_to_single_sampled
static const VkImageCreateFlagBits2KHR VK_IMAGE_CREATE_2_MULTISAMPLED_RENDER_TO_SINGLE_SAMPLED_BIT_EXT = 0x00040000ULL;
// Provided by VK_KHR_extended_flags with VK_KHR_video_maintenance1
static const VkImageCreateFlagBits2KHR VK_IMAGE_CREATE_2_VIDEO_PROFILE_INDEPENDENT_BIT_KHR = 0x00100000ULL;
```

## Description

- [VK\_IMAGE\_CREATE\_2\_SPARSE\_BINDING\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateFlagBits2KHR.html) specifies that the image will be backed using sparse memory binding.
- [VK\_IMAGE\_CREATE\_2\_SPARSE\_RESIDENCY\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateFlagBits2KHR.html) specifies that the image **can** be partially backed using sparse memory binding. Images created with this flag **must** also be created with the [VK\_IMAGE\_CREATE\_2\_SPARSE\_BINDING\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateFlagBits2KHR.html) flag.
- [VK\_IMAGE\_CREATE\_2\_SPARSE\_ALIASED\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateFlagBits2KHR.html) specifies that the image will be backed using sparse memory binding with memory ranges that might also simultaneously be backing another image (or another portion of the same image). Images created with this flag **must** also be created with the [VK\_IMAGE\_CREATE\_2\_SPARSE\_BINDING\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateFlagBits2KHR.html) flag.
- [VK\_IMAGE\_CREATE\_2\_MUTABLE\_FORMAT\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateFlagBits2KHR.html) specifies that the image **can** be used to create a `VkImageView` with a different format from the image. For [multi-planar formats](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#formats-multiplanar), [VK\_IMAGE\_CREATE\_2\_MUTABLE\_FORMAT\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateFlagBits2KHR.html) specifies that a `VkImageView` can be created of a *plane* of the image.
- [VK\_IMAGE\_CREATE\_2\_CUBE\_COMPATIBLE\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateFlagBits2KHR.html) specifies that the image **can** be used to create a `VkImageView` of type [VK\_IMAGE\_VIEW\_TYPE\_CUBE](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageViewType.html) or [VK\_IMAGE\_VIEW\_TYPE\_CUBE\_ARRAY](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageViewType.html).
- [VK\_IMAGE\_CREATE\_2\_2D\_ARRAY\_COMPATIBLE\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateFlagBits2KHR.html) specifies that the image **can** be used to create a `VkImageView` of type [VK\_IMAGE\_VIEW\_TYPE\_2D](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageViewType.html) or [VK\_IMAGE\_VIEW\_TYPE\_2D\_ARRAY](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageViewType.html).
- [VK\_IMAGE\_CREATE\_2\_2D\_VIEW\_COMPATIBLE\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateFlagBits2KHR.html) specifies that the image **can** be used to create a `VkImageView` of type [VK\_IMAGE\_VIEW\_TYPE\_2D](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageViewType.html).
- [VK\_IMAGE\_CREATE\_2\_PROTECTED\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateFlagBits2KHR.html) specifies that the image is a protected image.
- [VK\_IMAGE\_CREATE\_2\_SPLIT\_INSTANCE\_BIND\_REGIONS\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateFlagBits2KHR.html) specifies that the image **can** be used with a non-zero value of the `splitInstanceBindRegionCount` member of a [VkBindImageMemoryDeviceGroupInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkBindImageMemoryDeviceGroupInfo.html) structure passed into [vkBindImageMemory2](https://docs.vulkan.org/refpages/latest/refpages/source/vkBindImageMemory2.html). This flag also has the effect of making the image use the standard sparse image block dimensions.
- [VK\_IMAGE\_CREATE\_2\_BLOCK\_TEXEL\_VIEW\_COMPATIBLE\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateFlagBits2KHR.html) specifies that the image having a compressed format **can** be used to create a `VkImageView` with an uncompressed format where each texel in the image view corresponds to a compressed texel block of the image.
- [VK\_IMAGE\_CREATE\_2\_EXTENDED\_USAGE\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateFlagBits2KHR.html) specifies that the image **can** be created with usage flags that are not supported for the format the image is created with but are supported for at least one format a `VkImageView` created from the image **can** have.
- [VK\_IMAGE\_CREATE\_2\_DISJOINT\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateFlagBits2KHR.html) specifies that an image with a [multi-planar format](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#formats-multiplanar) **must** have each plane separately bound to memory, rather than having a single memory binding for the whole image; the presence of this bit distinguishes a *disjoint image* from an image without this bit set.
- [VK\_IMAGE\_CREATE\_2\_ALIAS\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateFlagBits2KHR.html) specifies that two images created with the same creation parameters and aliased to the same memory **can** interpret the contents of the memory consistently with each other, subject to the rules described in the [Memory Aliasing](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#resources-memory-aliasing) section. This flag further specifies that each plane of a *disjoint* image **can** share an in-memory non-linear representation with single-plane images, and that a single-plane image **can** share an in-memory non-linear representation with a plane of a multi-planar disjoint image, according to the rules in [https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#formats-compatible-planes](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#formats-compatible-planes). If the `pNext` chain includes a [VkExternalMemoryImageCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalMemoryImageCreateInfo.html) or [VkExternalMemoryImageCreateInfoNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalMemoryImageCreateInfoNV.html) structure whose `handleTypes` member is not `0`, it is as if [VK\_IMAGE\_CREATE\_2\_ALIAS\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateFlagBits2KHR.html) is set.
- [VK\_IMAGE\_CREATE\_2\_SAMPLE\_LOCATIONS\_COMPATIBLE\_DEPTH\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateFlagBits2KHR.html) specifies that an image with a depth or depth/stencil format **can** be used with custom sample locations when used as a depth/stencil attachment.
- [VK\_IMAGE\_CREATE\_2\_CORNER\_SAMPLED\_BIT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateFlagBits2KHR.html) specifies that the image is a [corner-sampled image](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#resources-images-corner-sampled).
- [VK\_IMAGE\_CREATE\_2\_SUBSAMPLED\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateFlagBits2KHR.html) specifies that an image **can** be in a subsampled format which **may** be more optimal when written as an attachment by a render pass that has a fragment density map attachment. Accessing a subsampled image has additional considerations:

  - Image data read as an image sampler will be [poison](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#fundamentals-poison) if the sampler was not created with `flags` containing [VK\_SAMPLER\_CREATE\_SUBSAMPLED\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerCreateFlagBits.html) or was not sampled through the use of a combined image sampler with an immutable sampler in `VkDescriptorSetLayoutBinding`.
  - Image data read with an input attachment will be [poison](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#fundamentals-poison) if the contents were not written as an attachment in an earlier subpass of the same render pass.
  - Image data read as an image sampler in the fragment shader will additionally be read by the device during [VK\_PIPELINE\_STAGE\_VERTEX\_SHADER\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits.html) if [`VkPhysicalDeviceFragmentDensityMap2PropertiesEXT`::`subsampledCoarseReconstructionEarlyAccess`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#limits-subsampledCoarseReconstructionEarlyAccess) is [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html) and the sampler was created with `flags` containing [VK\_SAMPLER\_CREATE\_SUBSAMPLED\_COARSE\_RECONSTRUCTION\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerCreateFlagBits.html).
  - Image data read with load operations are resampled to the fragment density of the render pass if [`VkPhysicalDeviceFragmentDensityMap2PropertiesEXT`::`subsampledLoads`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#limits-subsampledLoads) is [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html). Otherwise, values of image data are [poison](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#fundamentals-poison).
  - Image contents outside of the render area become [poison](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#fundamentals-poison) if the image is stored as a render pass attachment.
- [VK\_IMAGE\_CREATE\_2\_FRAGMENT\_DENSITY\_MAP\_OFFSET\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateFlagBits2KHR.html) specifies that an image **can** be used in a render pass with non-zero [fragment density map offsets](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#renderpass-fragmentdensitymapoffsets). In a render pass with non-zero offsets, fragment density map attachments, input attachments, color attachments, depth/stencil attachment, resolve attachments, and preserve attachments **must** be created with [VK\_IMAGE\_CREATE\_2\_FRAGMENT\_DENSITY\_MAP\_OFFSET\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateFlagBits2KHR.html).
- [VK\_IMAGE\_CREATE\_2\_DESCRIPTOR\_BUFFER\_CAPTURE\_REPLAY\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateFlagBits2KHR.html) specifies that the image **can** be used with descriptor buffers when capturing and replaying (e.g. for trace capture and replay), see [VkOpaqueCaptureDescriptorDataCreateInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkOpaqueCaptureDescriptorDataCreateInfoEXT.html) for more detail.
- [VK\_IMAGE\_CREATE\_2\_MULTISAMPLED\_RENDER\_TO\_SINGLE\_SAMPLED\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateFlagBits2KHR.html) specifies that an image **can** be used with [multisampled rendering as a single-sampled framebuffer attachment](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#multisampled-render-to-single-sampled).
- [VK\_IMAGE\_CREATE\_2\_VIDEO\_PROFILE\_INDEPENDENT\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateFlagBits2KHR.html) specifies that the image **can** be used in [video coding operations](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#video-coding) without having to specify at image creation time the set of video profiles the image will be used with, except for images used only as [DPB](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#dpb) pictures, as long as the image is otherwise [compatible](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#video-profile-compatibility) with the video profile in question.

  > This enables exchanging video picture data without additional copies or conversions when used as:
  >
  > - [Decode output pictures](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#decode-output-picture), regardless of the video profile used to produce them.
  > - [Encode input pictures](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#encode-input-picture), regardless of the video profile used to consume them.
  >
  > This includes images created with both [VK\_IMAGE\_USAGE\_VIDEO\_DECODE\_DST\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageUsageFlagBits.html) and [VK\_IMAGE\_USAGE\_VIDEO\_DECODE\_DPB\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageUsageFlagBits.html), which is necessary to use the same video picture as the [reconstructed picture](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#reconstructed-picture) and [decode output picture](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#decode-output-picture) in a video decode operation on implementations supporting [VK\_VIDEO\_DECODE\_CAPABILITY\_DPB\_AND\_OUTPUT\_COINCIDE\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoDecodeCapabilityFlagBitsKHR.html).
  >
  > However, images with only DPB usage remain tied to the video profiles the image was created with, as the data layout of such DPB-only images **may** be implementation- and codec-dependent.
  >
  > If an application would like to share or reuse the device memory backing such images (e.g. for the purposes of temporal aliasing), then it **should** create separate image objects for each video profile and bind them to the same underlying device memory range, similar to how memory resources **can** be shared across separate video sessions or any other memory-backed resource.

See [Sparse Resource Features](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#sparsememory-sparseresourcefeatures) and [Sparse Physical Device Features](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#sparsememory-physicalfeatures) for more details.

## See Also

[VK\_KHR\_extended\_flags](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_extended_flags.html), [VkImageCreateFlags2KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageCreateFlags2KHR.html)
