[**VkAccessFlagBits2**](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits2.html) — Access flags for VkAccessFlags2

Bits which **can** be set in the `srcAccessMask` and `dstAccessMask` members of [VkMemoryBarrier2](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryBarrier2.html), [VkImageMemoryBarrier2](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageMemoryBarrier2.html), and [VkBufferMemoryBarrier2](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferMemoryBarrier2.html), specifying access behavior, are:

```c
// Provided by VK_VERSION_1_3
// Flag bits for VkAccessFlagBits2
typedef VkFlags64 VkAccessFlagBits2;
static const VkAccessFlagBits2 VK_ACCESS_2_NONE = 0ULL;
static const VkAccessFlagBits2 VK_ACCESS_2_INDIRECT_COMMAND_READ_BIT = 0x00000001ULL;
static const VkAccessFlagBits2 VK_ACCESS_2_INDEX_READ_BIT = 0x00000002ULL;
static const VkAccessFlagBits2 VK_ACCESS_2_VERTEX_ATTRIBUTE_READ_BIT = 0x00000004ULL;
static const VkAccessFlagBits2 VK_ACCESS_2_UNIFORM_READ_BIT = 0x00000008ULL;
static const VkAccessFlagBits2 VK_ACCESS_2_INPUT_ATTACHMENT_READ_BIT = 0x00000010ULL;
static const VkAccessFlagBits2 VK_ACCESS_2_SHADER_READ_BIT = 0x00000020ULL;
static const VkAccessFlagBits2 VK_ACCESS_2_SHADER_WRITE_BIT = 0x00000040ULL;
static const VkAccessFlagBits2 VK_ACCESS_2_COLOR_ATTACHMENT_READ_BIT = 0x00000080ULL;
static const VkAccessFlagBits2 VK_ACCESS_2_COLOR_ATTACHMENT_WRITE_BIT = 0x00000100ULL;
static const VkAccessFlagBits2 VK_ACCESS_2_DEPTH_STENCIL_ATTACHMENT_READ_BIT = 0x00000200ULL;
static const VkAccessFlagBits2 VK_ACCESS_2_DEPTH_STENCIL_ATTACHMENT_WRITE_BIT = 0x00000400ULL;
static const VkAccessFlagBits2 VK_ACCESS_2_TRANSFER_READ_BIT = 0x00000800ULL;
static const VkAccessFlagBits2 VK_ACCESS_2_TRANSFER_WRITE_BIT = 0x00001000ULL;
static const VkAccessFlagBits2 VK_ACCESS_2_HOST_READ_BIT = 0x00002000ULL;
static const VkAccessFlagBits2 VK_ACCESS_2_HOST_WRITE_BIT = 0x00004000ULL;
static const VkAccessFlagBits2 VK_ACCESS_2_MEMORY_READ_BIT = 0x00008000ULL;
static const VkAccessFlagBits2 VK_ACCESS_2_MEMORY_WRITE_BIT = 0x00010000ULL;
static const VkAccessFlagBits2 VK_ACCESS_2_SHADER_SAMPLED_READ_BIT = 0x100000000ULL;
static const VkAccessFlagBits2 VK_ACCESS_2_SHADER_STORAGE_READ_BIT = 0x200000000ULL;
static const VkAccessFlagBits2 VK_ACCESS_2_SHADER_STORAGE_WRITE_BIT = 0x400000000ULL;
// Provided by VK_KHR_video_decode_queue
static const VkAccessFlagBits2 VK_ACCESS_2_VIDEO_DECODE_READ_BIT_KHR = 0x800000000ULL;
// Provided by VK_KHR_video_decode_queue
static const VkAccessFlagBits2 VK_ACCESS_2_VIDEO_DECODE_WRITE_BIT_KHR = 0x1000000000ULL;
// Provided by VK_EXT_descriptor_heap
static const VkAccessFlagBits2 VK_ACCESS_2_SAMPLER_HEAP_READ_BIT_EXT = 0x200000000000000ULL;
// Provided by VK_EXT_descriptor_heap
static const VkAccessFlagBits2 VK_ACCESS_2_RESOURCE_HEAP_READ_BIT_EXT = 0x400000000000000ULL;
// Provided by VK_KHR_video_encode_queue
static const VkAccessFlagBits2 VK_ACCESS_2_VIDEO_ENCODE_READ_BIT_KHR = 0x2000000000ULL;
// Provided by VK_KHR_video_encode_queue
static const VkAccessFlagBits2 VK_ACCESS_2_VIDEO_ENCODE_WRITE_BIT_KHR = 0x4000000000ULL;
// Provided by VK_QCOM_tile_shading
static const VkAccessFlagBits2 VK_ACCESS_2_SHADER_TILE_ATTACHMENT_READ_BIT_QCOM = 0x8000000000000ULL;
// Provided by VK_QCOM_tile_shading
static const VkAccessFlagBits2 VK_ACCESS_2_SHADER_TILE_ATTACHMENT_WRITE_BIT_QCOM = 0x10000000000000ULL;
// Provided by VK_KHR_synchronization2
static const VkAccessFlagBits2 VK_ACCESS_2_NONE_KHR = 0ULL;
// Provided by VK_KHR_synchronization2
static const VkAccessFlagBits2 VK_ACCESS_2_INDIRECT_COMMAND_READ_BIT_KHR = 0x00000001ULL;
// Provided by VK_KHR_synchronization2
static const VkAccessFlagBits2 VK_ACCESS_2_INDEX_READ_BIT_KHR = 0x00000002ULL;
// Provided by VK_KHR_synchronization2
static const VkAccessFlagBits2 VK_ACCESS_2_VERTEX_ATTRIBUTE_READ_BIT_KHR = 0x00000004ULL;
// Provided by VK_KHR_synchronization2
static const VkAccessFlagBits2 VK_ACCESS_2_UNIFORM_READ_BIT_KHR = 0x00000008ULL;
// Provided by VK_KHR_synchronization2
static const VkAccessFlagBits2 VK_ACCESS_2_INPUT_ATTACHMENT_READ_BIT_KHR = 0x00000010ULL;
// Provided by VK_KHR_synchronization2
static const VkAccessFlagBits2 VK_ACCESS_2_SHADER_READ_BIT_KHR = 0x00000020ULL;
// Provided by VK_KHR_synchronization2
static const VkAccessFlagBits2 VK_ACCESS_2_SHADER_WRITE_BIT_KHR = 0x00000040ULL;
// Provided by VK_KHR_synchronization2
static const VkAccessFlagBits2 VK_ACCESS_2_COLOR_ATTACHMENT_READ_BIT_KHR = 0x00000080ULL;
// Provided by VK_KHR_synchronization2
static const VkAccessFlagBits2 VK_ACCESS_2_COLOR_ATTACHMENT_WRITE_BIT_KHR = 0x00000100ULL;
// Provided by VK_KHR_synchronization2
static const VkAccessFlagBits2 VK_ACCESS_2_DEPTH_STENCIL_ATTACHMENT_READ_BIT_KHR = 0x00000200ULL;
// Provided by VK_KHR_synchronization2
static const VkAccessFlagBits2 VK_ACCESS_2_DEPTH_STENCIL_ATTACHMENT_WRITE_BIT_KHR = 0x00000400ULL;
// Provided by VK_KHR_synchronization2
static const VkAccessFlagBits2 VK_ACCESS_2_TRANSFER_READ_BIT_KHR = 0x00000800ULL;
// Provided by VK_KHR_synchronization2
static const VkAccessFlagBits2 VK_ACCESS_2_TRANSFER_WRITE_BIT_KHR = 0x00001000ULL;
// Provided by VK_KHR_synchronization2
static const VkAccessFlagBits2 VK_ACCESS_2_HOST_READ_BIT_KHR = 0x00002000ULL;
// Provided by VK_KHR_synchronization2
static const VkAccessFlagBits2 VK_ACCESS_2_HOST_WRITE_BIT_KHR = 0x00004000ULL;
// Provided by VK_KHR_synchronization2
static const VkAccessFlagBits2 VK_ACCESS_2_MEMORY_READ_BIT_KHR = 0x00008000ULL;
// Provided by VK_KHR_synchronization2
static const VkAccessFlagBits2 VK_ACCESS_2_MEMORY_WRITE_BIT_KHR = 0x00010000ULL;
// Provided by VK_KHR_synchronization2
static const VkAccessFlagBits2 VK_ACCESS_2_SHADER_SAMPLED_READ_BIT_KHR = 0x100000000ULL;
// Provided by VK_KHR_synchronization2
static const VkAccessFlagBits2 VK_ACCESS_2_SHADER_STORAGE_READ_BIT_KHR = 0x200000000ULL;
// Provided by VK_KHR_synchronization2
static const VkAccessFlagBits2 VK_ACCESS_2_SHADER_STORAGE_WRITE_BIT_KHR = 0x400000000ULL;
// Provided by VK_KHR_synchronization2 with VK_EXT_transform_feedback
static const VkAccessFlagBits2 VK_ACCESS_2_TRANSFORM_FEEDBACK_WRITE_BIT_EXT = 0x02000000ULL;
// Provided by VK_KHR_synchronization2 with VK_EXT_transform_feedback
static const VkAccessFlagBits2 VK_ACCESS_2_TRANSFORM_FEEDBACK_COUNTER_READ_BIT_EXT = 0x04000000ULL;
// Provided by VK_KHR_synchronization2 with VK_EXT_transform_feedback
static const VkAccessFlagBits2 VK_ACCESS_2_TRANSFORM_FEEDBACK_COUNTER_WRITE_BIT_EXT = 0x08000000ULL;
// Provided by VK_KHR_synchronization2 with VK_EXT_conditional_rendering
static const VkAccessFlagBits2 VK_ACCESS_2_CONDITIONAL_RENDERING_READ_BIT_EXT = 0x00100000ULL;
// Provided by VK_KHR_synchronization2 with VK_NV_device_generated_commands
static const VkAccessFlagBits2 VK_ACCESS_2_COMMAND_PREPROCESS_READ_BIT_NV = 0x00020000ULL;
// Provided by VK_KHR_synchronization2 with VK_NV_device_generated_commands
static const VkAccessFlagBits2 VK_ACCESS_2_COMMAND_PREPROCESS_WRITE_BIT_NV = 0x00040000ULL;
// Provided by VK_KHR_synchronization2 with VK_EXT_device_generated_commands
static const VkAccessFlagBits2 VK_ACCESS_2_COMMAND_PREPROCESS_READ_BIT_EXT = 0x00020000ULL;
// Provided by VK_KHR_synchronization2 with VK_EXT_device_generated_commands
static const VkAccessFlagBits2 VK_ACCESS_2_COMMAND_PREPROCESS_WRITE_BIT_EXT = 0x00040000ULL;
// Provided by VK_KHR_fragment_shading_rate with VK_KHR_synchronization2
static const VkAccessFlagBits2 VK_ACCESS_2_FRAGMENT_SHADING_RATE_ATTACHMENT_READ_BIT_KHR = 0x00800000ULL;
// Provided by VK_KHR_synchronization2 with VK_NV_shading_rate_image
static const VkAccessFlagBits2 VK_ACCESS_2_SHADING_RATE_IMAGE_READ_BIT_NV = 0x00800000ULL;
// Provided by VK_KHR_acceleration_structure with VK_KHR_synchronization2
static const VkAccessFlagBits2 VK_ACCESS_2_ACCELERATION_STRUCTURE_READ_BIT_KHR = 0x00200000ULL;
// Provided by VK_KHR_acceleration_structure with VK_KHR_synchronization2
static const VkAccessFlagBits2 VK_ACCESS_2_ACCELERATION_STRUCTURE_WRITE_BIT_KHR = 0x00400000ULL;
// Provided by VK_KHR_synchronization2 with VK_NV_ray_tracing
static const VkAccessFlagBits2 VK_ACCESS_2_ACCELERATION_STRUCTURE_READ_BIT_NV = 0x00200000ULL;
// Provided by VK_KHR_synchronization2 with VK_NV_ray_tracing
static const VkAccessFlagBits2 VK_ACCESS_2_ACCELERATION_STRUCTURE_WRITE_BIT_NV = 0x00400000ULL;
// Provided by VK_KHR_synchronization2 with VK_EXT_fragment_density_map
static const VkAccessFlagBits2 VK_ACCESS_2_FRAGMENT_DENSITY_MAP_READ_BIT_EXT = 0x01000000ULL;
// Provided by VK_KHR_synchronization2 with VK_EXT_blend_operation_advanced
static const VkAccessFlagBits2 VK_ACCESS_2_COLOR_ATTACHMENT_READ_NONCOHERENT_BIT_EXT = 0x00080000ULL;
// Provided by VK_EXT_descriptor_buffer
static const VkAccessFlagBits2 VK_ACCESS_2_DESCRIPTOR_BUFFER_READ_BIT_EXT = 0x20000000000ULL;
// Provided by VK_HUAWEI_invocation_mask
static const VkAccessFlagBits2 VK_ACCESS_2_INVOCATION_MASK_READ_BIT_HUAWEI = 0x8000000000ULL;
// Provided by VK_KHR_ray_tracing_maintenance1 with (VK_KHR_synchronization2 or VK_VERSION_1_3) and VK_KHR_ray_tracing_pipeline
static const VkAccessFlagBits2 VK_ACCESS_2_SHADER_BINDING_TABLE_READ_BIT_KHR = 0x10000000000ULL;
// Provided by VK_EXT_opacity_micromap
static const VkAccessFlagBits2 VK_ACCESS_2_MICROMAP_READ_BIT_EXT = 0x100000000000ULL;
// Provided by VK_EXT_opacity_micromap
static const VkAccessFlagBits2 VK_ACCESS_2_MICROMAP_WRITE_BIT_EXT = 0x200000000000ULL;
// Provided by VK_NV_optical_flow
static const VkAccessFlagBits2 VK_ACCESS_2_OPTICAL_FLOW_READ_BIT_NV = 0x40000000000ULL;
// Provided by VK_NV_optical_flow
static const VkAccessFlagBits2 VK_ACCESS_2_OPTICAL_FLOW_WRITE_BIT_NV = 0x80000000000ULL;
// Provided by VK_ARM_data_graph
static const VkAccessFlagBits2 VK_ACCESS_2_DATA_GRAPH_READ_BIT_ARM = 0x800000000000ULL;
// Provided by VK_ARM_data_graph
static const VkAccessFlagBits2 VK_ACCESS_2_DATA_GRAPH_WRITE_BIT_ARM = 0x1000000000000ULL;
// Provided by VK_EXT_memory_decompression
static const VkAccessFlagBits2 VK_ACCESS_2_MEMORY_DECOMPRESSION_READ_BIT_EXT = 0x80000000000000ULL;
// Provided by VK_EXT_memory_decompression
static const VkAccessFlagBits2 VK_ACCESS_2_MEMORY_DECOMPRESSION_WRITE_BIT_EXT = 0x100000000000000ULL;
```

```c
// Provided by VK_KHR_synchronization2
// Equivalent to VkAccessFlagBits2
typedef VkAccessFlagBits2 VkAccessFlagBits2KHR;
```

## Description

- [VK\_ACCESS\_2\_NONE](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits2KHR.html) specifies no accesses.
- [VK\_ACCESS\_2\_MEMORY\_READ\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits2KHR.html) specifies all read accesses. It is always valid in any access mask, and is treated as equivalent to setting all `READ` access flags that are valid where it is used.
- [VK\_ACCESS\_2\_MEMORY\_WRITE\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits2KHR.html) specifies all write accesses. It is always valid in any access mask, and is treated as equivalent to setting all `WRITE` access flags that are valid where it is used.
- [VK\_ACCESS\_2\_INDIRECT\_COMMAND\_READ\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits2KHR.html) specifies read access to command data read from indirect buffers as part of an indirect build, trace, drawing or dispatch command. Such access occurs in the [VK\_PIPELINE\_STAGE\_2\_DRAW\_INDIRECT\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits2KHR.html) pipeline stage. It also specifies read access to command data read from indirect buffers as part of a copy command with access occurring in the [VK\_PIPELINE\_STAGE\_2\_COPY\_INDIRECT\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits2KHR.html) pipeline stage.
- [VK\_ACCESS\_2\_INDEX\_READ\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits2KHR.html) specifies read access to an index buffer as part of an indexed drawing command, bound by [vkCmdBindIndexBuffer2](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdBindIndexBuffer2.html) and [vkCmdBindIndexBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdBindIndexBuffer.html). Such access occurs in the [VK\_PIPELINE\_STAGE\_2\_INDEX\_INPUT\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits2KHR.html) pipeline stage.
- [VK\_ACCESS\_2\_VERTEX\_ATTRIBUTE\_READ\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits2KHR.html) specifies read access to a vertex buffer as part of a drawing command, bound by [vkCmdBindVertexBuffers](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdBindVertexBuffers.html). Such access occurs in the [VK\_PIPELINE\_STAGE\_2\_VERTEX\_ATTRIBUTE\_INPUT\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits2KHR.html) pipeline stage.
- [VK\_ACCESS\_2\_UNIFORM\_READ\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits2KHR.html) specifies read access to a [uniform buffer](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#descriptors-uniformbuffer) in any shader pipeline stage.
- [VK\_ACCESS\_2\_INPUT\_ATTACHMENT\_READ\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits2KHR.html) specifies read access to an [input attachment](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#renderpass) within a render pass during subpass shading or fragment shading. Such access occurs in the [VK\_PIPELINE\_STAGE\_2\_SUBPASS\_SHADER\_BIT\_HUAWEI](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits2KHR.html) or [VK\_PIPELINE\_STAGE\_2\_FRAGMENT\_SHADER\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits2KHR.html) pipeline stage.
- [VK\_ACCESS\_2\_SHADER\_SAMPLED\_READ\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits2KHR.html) specifies read access to a [uniform texel buffer](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#descriptors-uniformtexelbuffer) or [sampled image](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#descriptors-sampledimage) in any shader pipeline stage.
- [VK\_ACCESS\_2\_SHADER\_STORAGE\_READ\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits2KHR.html) specifies read access to a [storage buffer](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#descriptors-storagebuffer), [physical storage buffer](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#descriptors-physical-storage-buffer), [storage texel buffer](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#descriptors-storagetexelbuffer), or [storage image](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#descriptors-storageimage) in any shader pipeline stage.
- [VK\_ACCESS\_2\_SHADER\_BINDING\_TABLE\_READ\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits2KHR.html) specifies read access to a [shader binding table](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#shader-binding-table) in any shader pipeline stage.
- [VK\_ACCESS\_2\_SHADER\_READ\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits2KHR.html) is equivalent to the logical OR of:

  - [VK\_ACCESS\_2\_SHADER\_SAMPLED\_READ\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits2KHR.html)
  - [VK\_ACCESS\_2\_SHADER\_STORAGE\_READ\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits2KHR.html)
  - [VK\_ACCESS\_2\_SHADER\_BINDING\_TABLE\_READ\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits2KHR.html)
  - [VK\_ACCESS\_2\_SHADER\_TILE\_ATTACHMENT\_READ\_BIT\_QCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits2KHR.html)
- [VK\_ACCESS\_2\_SHADER\_STORAGE\_WRITE\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits2KHR.html) specifies write access to a [storage buffer](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#descriptors-storagebuffer), [physical storage buffer](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#descriptors-physical-storage-buffer), [storage texel buffer](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#descriptors-storagetexelbuffer), or [storage image](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#descriptors-storageimage) in any shader pipeline stage.
- [VK\_ACCESS\_2\_SHADER\_WRITE\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits2KHR.html) is equivalent to [VK\_ACCESS\_2\_SHADER\_STORAGE\_WRITE\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits2KHR.html).
- [VK\_ACCESS\_2\_COLOR\_ATTACHMENT\_READ\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits2KHR.html) specifies read access to a [color attachment](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#renderpass), such as via [blending](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#framebuffer-blending) (other than [advanced blend operations](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#framebuffer-blend-advanced)), [logic operations](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#framebuffer-logicop) or certain [render pass load operations](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#renderpass-load-operations) in the [VK\_PIPELINE\_STAGE\_2\_COLOR\_ATTACHMENT\_OUTPUT\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits2KHR.html) pipeline stage or via [fragment shader tile image reads](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#fragops-shader-tileimage-reads) in the [VK\_PIPELINE\_STAGE\_2\_FRAGMENT\_SHADER\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits2KHR.html) pipeline stage.
- [VK\_ACCESS\_2\_COLOR\_ATTACHMENT\_WRITE\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits2KHR.html) specifies write access to a [color attachment](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#renderpass) during a [render pass](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#renderpass) or via certain render pass [load](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#renderpass-load-operations), [store](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#renderpass-store-operations), and [multisample resolve](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#renderpass-resolve-operations) operations. This includes [multisample resolve](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#renderpass-resolve-operations) operations for depth/stencil resolve attachments. Such access occurs in the [VK\_PIPELINE\_STAGE\_2\_COLOR\_ATTACHMENT\_OUTPUT\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits2KHR.html) pipeline stage.
- [VK\_ACCESS\_2\_DEPTH\_STENCIL\_ATTACHMENT\_READ\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits2KHR.html) specifies read access to a [depth/stencil attachment](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#renderpass), via [depth or stencil operations](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#fragops-ds-state) or certain [render pass load operations](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#renderpass-load-operations) in the [VK\_PIPELINE\_STAGE\_2\_EARLY\_FRAGMENT\_TESTS\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits2KHR.html) or [VK\_PIPELINE\_STAGE\_2\_LATE\_FRAGMENT\_TESTS\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits2KHR.html) pipeline stages or via [fragment shader tile image reads](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#fragops-shader-tileimage-reads) in the [VK\_PIPELINE\_STAGE\_2\_FRAGMENT\_SHADER\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits2KHR.html) pipeline stage.
- [VK\_ACCESS\_2\_DEPTH\_STENCIL\_ATTACHMENT\_WRITE\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits2KHR.html) specifies write access to a [depth/stencil attachment](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#renderpass), via [depth or stencil operations](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#fragops-ds-state) or certain render pass [load](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#renderpass-load-operations) and [store](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#renderpass-store-operations) operations. Such access occurs in the [VK\_PIPELINE\_STAGE\_2\_EARLY\_FRAGMENT\_TESTS\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits2KHR.html) or [VK\_PIPELINE\_STAGE\_2\_LATE\_FRAGMENT\_TESTS\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits2KHR.html) pipeline stages.
- [VK\_ACCESS\_2\_TRANSFER\_READ\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits2KHR.html) specifies read access to an image or buffer in a [copy](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#copies) operation. Such access occurs in the [VK\_PIPELINE\_STAGE\_2\_COPY\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits2KHR.html), [VK\_PIPELINE\_STAGE\_2\_BLIT\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits2KHR.html), or [VK\_PIPELINE\_STAGE\_2\_RESOLVE\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits2KHR.html) pipeline stages.
- [VK\_ACCESS\_2\_TRANSFER\_WRITE\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits2KHR.html) specifies write access to an image or buffer in a [clear](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#clears) or [copy](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#copies) operation. Such access occurs in the [VK\_PIPELINE\_STAGE\_2\_COPY\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits2KHR.html), [VK\_PIPELINE\_STAGE\_2\_BLIT\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits2KHR.html), [VK\_PIPELINE\_STAGE\_2\_CLEAR\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits2KHR.html), or [VK\_PIPELINE\_STAGE\_2\_RESOLVE\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits2KHR.html) pipeline stages.
- [VK\_ACCESS\_2\_HOST\_READ\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits2KHR.html) specifies read access by a host operation. Accesses of this type are not performed through a resource, but directly on memory. Such access occurs in the [VK\_PIPELINE\_STAGE\_2\_HOST\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits2KHR.html) pipeline stage.
- [VK\_ACCESS\_2\_HOST\_WRITE\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits2KHR.html) specifies write access by a host operation. Accesses of this type are not performed through a resource, but directly on memory. Such access occurs in the [VK\_PIPELINE\_STAGE\_2\_HOST\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits2KHR.html) pipeline stage.
- [VK\_ACCESS\_2\_CONDITIONAL\_RENDERING\_READ\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits2KHR.html) specifies read access to a predicate as part of conditional rendering. Such access occurs in the [VK\_PIPELINE\_STAGE\_2\_CONDITIONAL\_RENDERING\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits2KHR.html) pipeline stage.
- [VK\_ACCESS\_2\_TRANSFORM\_FEEDBACK\_WRITE\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits2KHR.html) specifies write access to a transform feedback buffer made when transform feedback is active. Such access occurs in the [VK\_PIPELINE\_STAGE\_2\_TRANSFORM\_FEEDBACK\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits2KHR.html) pipeline stage.
- [VK\_ACCESS\_2\_TRANSFORM\_FEEDBACK\_COUNTER\_READ\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits2KHR.html) specifies read access to a transform feedback counter buffer which is read when [vkCmdBeginTransformFeedbackEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdBeginTransformFeedbackEXT.html) executes. Such access occurs in the [VK\_PIPELINE\_STAGE\_2\_TRANSFORM\_FEEDBACK\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits2KHR.html) pipeline stage.
- [VK\_ACCESS\_2\_TRANSFORM\_FEEDBACK\_COUNTER\_WRITE\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits2KHR.html) specifies write access to a transform feedback counter buffer which is written when [vkCmdEndTransformFeedbackEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdEndTransformFeedbackEXT.html) executes. Such access occurs in the [VK\_PIPELINE\_STAGE\_2\_TRANSFORM\_FEEDBACK\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits2KHR.html) pipeline stage.
- [VK\_ACCESS\_2\_COMMAND\_PREPROCESS\_READ\_BIT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits2KHR.html) specifies reads from buffer inputs to [vkCmdPreprocessGeneratedCommandsNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdPreprocessGeneratedCommandsNV.html). Such access occurs in the [VK\_PIPELINE\_STAGE\_2\_COMMAND\_PREPROCESS\_BIT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits2KHR.html) pipeline stage.
- [VK\_ACCESS\_2\_COMMAND\_PREPROCESS\_WRITE\_BIT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits2KHR.html) specifies writes to the target command buffer preprocess outputs. Such access occurs in the [VK\_PIPELINE\_STAGE\_2\_COMMAND\_PREPROCESS\_BIT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits2KHR.html) pipeline stage.
- [VK\_ACCESS\_2\_COMMAND\_PREPROCESS\_READ\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits2KHR.html) specifies reads from buffer inputs to [vkCmdPreprocessGeneratedCommandsEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdPreprocessGeneratedCommandsEXT.html). Such access occurs in the [VK\_PIPELINE\_STAGE\_2\_COMMAND\_PREPROCESS\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits2KHR.html) pipeline stage.
- [VK\_ACCESS\_2\_COMMAND\_PREPROCESS\_WRITE\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits2KHR.html) specifies writes to the target command buffer preprocess outputs. Such access occurs in the [VK\_PIPELINE\_STAGE\_2\_COMMAND\_PREPROCESS\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits2KHR.html) pipeline stage.
- [VK\_ACCESS\_2\_MEMORY\_DECOMPRESSION\_READ\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits2KHR.html) specifies read access to memory in decompression commands [vkCmdDecompressMemoryEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdDecompressMemoryEXT.html) and [vkCmdDecompressMemoryIndirectCountEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdDecompressMemoryIndirectCountEXT.html). Such access occurs in the [VK\_PIPELINE\_STAGE\_2\_MEMORY\_DECOMPRESSION\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits2KHR.html) pipeline stage.
- [VK\_ACCESS\_2\_MEMORY\_DECOMPRESSION\_WRITE\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits2KHR.html) specifies write access to memory in decompression commands [vkCmdDecompressMemoryEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdDecompressMemoryEXT.html) and [vkCmdDecompressMemoryIndirectCountEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdDecompressMemoryIndirectCountEXT.html). Such access occurs in the [VK\_PIPELINE\_STAGE\_2\_MEMORY\_DECOMPRESSION\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits2KHR.html) pipeline stage.
- [VK\_ACCESS\_2\_COLOR\_ATTACHMENT\_READ\_NONCOHERENT\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits2KHR.html) specifies read access to [color attachments](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#renderpass), including [advanced blend operations](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#framebuffer-blend-advanced). Such access occurs in the [VK\_PIPELINE\_STAGE\_2\_COLOR\_ATTACHMENT\_OUTPUT\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits2KHR.html) pipeline stage.
- [VK\_ACCESS\_2\_INVOCATION\_MASK\_READ\_BIT\_HUAWEI](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits2KHR.html) specifies read access to an invocation mask image in the [VK\_PIPELINE\_STAGE\_2\_INVOCATION\_MASK\_BIT\_HUAWEI](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits2KHR.html) pipeline stage.
- [VK\_ACCESS\_2\_ACCELERATION\_STRUCTURE\_READ\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits2KHR.html) specifies read access to an acceleration structure as part of a trace, build, or copy command, or to an [acceleration structure scratch buffer](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#acceleration-structure-scratch) as part of a build command. Such access occurs in the [VK\_PIPELINE\_STAGE\_2\_RAY\_TRACING\_SHADER\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits2KHR.html) pipeline stage or [VK\_PIPELINE\_STAGE\_2\_ACCELERATION\_STRUCTURE\_BUILD\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits2KHR.html) pipeline stage.
- [VK\_ACCESS\_2\_ACCELERATION\_STRUCTURE\_WRITE\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits2KHR.html) specifies write access to an acceleration structure or [acceleration structure scratch buffer](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#acceleration-structure-scratch) as part of a build or copy command. Such access occurs in the [VK\_PIPELINE\_STAGE\_2\_ACCELERATION\_STRUCTURE\_BUILD\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits2KHR.html) pipeline stage.
- [VK\_ACCESS\_2\_FRAGMENT\_DENSITY\_MAP\_READ\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits2KHR.html) specifies read access to a [fragment density map attachment](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#renderpass-fragmentdensitymapattachment) during dynamic [fragment density map operations](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#fragmentdensitymapops). Such access occurs in the [VK\_PIPELINE\_STAGE\_2\_FRAGMENT\_DENSITY\_PROCESS\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits2KHR.html) pipeline stage.
- [VK\_ACCESS\_2\_FRAGMENT\_SHADING\_RATE\_ATTACHMENT\_READ\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits2KHR.html) specifies read access to a fragment shading rate attachment during rasterization. Such access occurs in the [VK\_PIPELINE\_STAGE\_2\_FRAGMENT\_SHADING\_RATE\_ATTACHMENT\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits2KHR.html) pipeline stage.
- [VK\_ACCESS\_2\_SHADING\_RATE\_IMAGE\_READ\_BIT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits2KHR.html) specifies read access to a shading rate image during rasterization. Such access occurs in the [VK\_PIPELINE\_STAGE\_2\_SHADING\_RATE\_IMAGE\_BIT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits2KHR.html) pipeline stage. It is equivalent to [VK\_ACCESS\_2\_FRAGMENT\_SHADING\_RATE\_ATTACHMENT\_READ\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits2KHR.html).
- [VK\_ACCESS\_2\_VIDEO\_DECODE\_READ\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits2KHR.html) specifies read access to an image or buffer resource in a [video decode operation](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#video-decode-operations). Such access occurs in the [VK\_PIPELINE\_STAGE\_2\_VIDEO\_DECODE\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits2KHR.html) pipeline stage.
- [VK\_ACCESS\_2\_VIDEO\_DECODE\_WRITE\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits2KHR.html) specifies write access to an image or buffer resource in a [video decode operation](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#video-decode-operations). Such access occurs in the [VK\_PIPELINE\_STAGE\_2\_VIDEO\_DECODE\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits2KHR.html) pipeline stage.
- [VK\_ACCESS\_2\_VIDEO\_ENCODE\_READ\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits2KHR.html) specifies read access to an image or buffer resource in a [video encode operation](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#video-encode-operations). Such access occurs in the [VK\_PIPELINE\_STAGE\_2\_VIDEO\_ENCODE\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits2KHR.html) pipeline stage.
- [VK\_ACCESS\_2\_VIDEO\_ENCODE\_WRITE\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits2KHR.html) specifies write access to an image or buffer resource in a [video encode operation](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#video-encode-operations). Such access occurs in the [VK\_PIPELINE\_STAGE\_2\_VIDEO\_ENCODE\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits2KHR.html) pipeline stage.
- [VK\_ACCESS\_2\_DESCRIPTOR\_BUFFER\_READ\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits2KHR.html) specifies read access to a [descriptor buffer](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#descriptorbuffers) in any shader pipeline stage.
- [VK\_ACCESS\_2\_OPTICAL\_FLOW\_READ\_BIT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits2KHR.html) specifies read access to an image or buffer resource as part of a [optical flow operation](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#opticalflow-operations). Such access occurs in the [VK\_PIPELINE\_STAGE\_2\_OPTICAL\_FLOW\_BIT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits2KHR.html) pipeline stage.
- [VK\_ACCESS\_2\_OPTICAL\_FLOW\_WRITE\_BIT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits2KHR.html) specifies write access to an image or buffer resource as part of a [optical flow operation](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#opticalflow-operations). Such access occurs in the [VK\_PIPELINE\_STAGE\_2\_OPTICAL\_FLOW\_BIT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits2KHR.html) pipeline stage.
- [VK\_ACCESS\_2\_MICROMAP\_WRITE\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits2KHR.html) specifies write access to a micromap object. Such access occurs in the [VK\_PIPELINE\_STAGE\_2\_MICROMAP\_BUILD\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits2KHR.html) pipeline stage.
- [VK\_ACCESS\_2\_MICROMAP\_READ\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits2KHR.html) specifies read access to a micromap object. Such access occurs in the [VK\_PIPELINE\_STAGE\_2\_MICROMAP\_BUILD\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits2KHR.html) and [VK\_PIPELINE\_STAGE\_2\_ACCELERATION\_STRUCTURE\_BUILD\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits2KHR.html) pipeline stages.
- [VK\_ACCESS\_2\_SHADER\_TILE\_ATTACHMENT\_READ\_BIT\_QCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits2KHR.html) specifies read access to a [tile attachment](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#renderpass-tile-shading-attachment-access). Such access occurs in the [VK\_PIPELINE\_STAGE\_2\_FRAGMENT\_SHADER\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits2KHR.html) or [VK\_PIPELINE\_STAGE\_2\_COMPUTE\_SHADER\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits2KHR.html) pipeline stages.
- [VK\_ACCESS\_2\_SHADER\_TILE\_ATTACHMENT\_WRITE\_BIT\_QCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits2KHR.html) specifies write access to a [tile attachment](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#renderpass-tile-shading-attachment-access). Such access occurs in the [VK\_PIPELINE\_STAGE\_2\_FRAGMENT\_SHADER\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits2KHR.html) or [VK\_PIPELINE\_STAGE\_2\_COMPUTE\_SHADER\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits2KHR.html) pipeline stages.
- [VK\_ACCESS\_2\_DATA\_GRAPH\_READ\_BIT\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits2KHR.html) specifies read access to resources in the [VK\_PIPELINE\_STAGE\_2\_DATA\_GRAPH\_BIT\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits2KHR.html) pipeline stage.
- [VK\_ACCESS\_2\_DATA\_GRAPH\_WRITE\_BIT\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits2KHR.html) specifies write access to resources in the [VK\_PIPELINE\_STAGE\_2\_DATA\_GRAPH\_BIT\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits2KHR.html) pipeline stage.
- [VK\_ACCESS\_2\_SAMPLER\_HEAP\_READ\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits2KHR.html) specifies read access to a sampler heap in any shader pipeline stage.
- [VK\_ACCESS\_2\_RESOURCE\_HEAP\_READ\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits2KHR.html) specifies read access to a resource heap in any shader pipeline stage.

Certain access types are only performed by a subset of pipeline stages, as described in more detail for [VkAccessFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits.html). The [Supported Access Types](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#synchronization-access-types-supported) table lists, for each access flag, which pipeline stages **can** perform that type of access.

> In situations where an application wishes to select all access types for a given set of pipeline stages, [VK\_ACCESS\_2\_MEMORY\_READ\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits2KHR.html) or [VK\_ACCESS\_2\_MEMORY\_WRITE\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits2KHR.html) can be used. This is particularly useful when specifying stages that only have a single access type.

> The `VkAccessFlags2` bitmask goes beyond the 31 individual bit flags allowable within a C99 enum, which is how [VkAccessFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlagBits.html) is defined. The first 31 values are common to both, and are interchangeable.

## See Also

[VK\_KHR\_synchronization2](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_synchronization2.html), [VK\_VERSION\_1\_3](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_3.html), [VkAccessFlags2](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlags2.html)
