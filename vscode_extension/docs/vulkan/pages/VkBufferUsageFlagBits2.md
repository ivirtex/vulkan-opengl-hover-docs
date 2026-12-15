[**VkBufferUsageFlagBits2**](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferUsageFlagBits2.html) — Bitmask specifying allowed usage of a buffer

Bits which **can** be set in [VkBufferUsageFlags2CreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferUsageFlags2CreateInfo.html)::`usage`, specifying usage behavior of a buffer, are:

```c
// Provided by VK_VERSION_1_4
// Flag bits for VkBufferUsageFlagBits2
typedef VkFlags64 VkBufferUsageFlagBits2;
static const VkBufferUsageFlagBits2 VK_BUFFER_USAGE_2_TRANSFER_SRC_BIT = 0x00000001ULL;
static const VkBufferUsageFlagBits2 VK_BUFFER_USAGE_2_TRANSFER_DST_BIT = 0x00000002ULL;
static const VkBufferUsageFlagBits2 VK_BUFFER_USAGE_2_UNIFORM_TEXEL_BUFFER_BIT = 0x00000004ULL;
static const VkBufferUsageFlagBits2 VK_BUFFER_USAGE_2_STORAGE_TEXEL_BUFFER_BIT = 0x00000008ULL;
static const VkBufferUsageFlagBits2 VK_BUFFER_USAGE_2_UNIFORM_BUFFER_BIT = 0x00000010ULL;
static const VkBufferUsageFlagBits2 VK_BUFFER_USAGE_2_STORAGE_BUFFER_BIT = 0x00000020ULL;
static const VkBufferUsageFlagBits2 VK_BUFFER_USAGE_2_INDEX_BUFFER_BIT = 0x00000040ULL;
static const VkBufferUsageFlagBits2 VK_BUFFER_USAGE_2_VERTEX_BUFFER_BIT = 0x00000080ULL;
static const VkBufferUsageFlagBits2 VK_BUFFER_USAGE_2_INDIRECT_BUFFER_BIT = 0x00000100ULL;
// Provided by VK_VERSION_1_4
static const VkBufferUsageFlagBits2 VK_BUFFER_USAGE_2_SHADER_DEVICE_ADDRESS_BIT = 0x00020000ULL;
// Provided by VK_AMDX_shader_enqueue with VK_VERSION_1_4 or VK_KHR_extended_flags or VK_KHR_maintenance5
#ifdef VK_ENABLE_BETA_EXTENSIONS
static const VkBufferUsageFlagBits2 VK_BUFFER_USAGE_2_EXECUTION_GRAPH_SCRATCH_BIT_AMDX = 0x02000000ULL;
#endif
// Provided by VK_EXT_descriptor_heap
static const VkBufferUsageFlagBits2 VK_BUFFER_USAGE_2_DESCRIPTOR_HEAP_BIT_EXT = 0x10000000ULL;
// Provided by VK_KHR_extended_flags with VK_EXT_opacity_micromap, VK_EXT_opacity_micromap with VK_KHR_maintenance5 or VK_VERSION_1_4
static const VkBufferUsageFlagBits2 VK_BUFFER_USAGE_2_MICROMAP_BUILD_INPUT_READ_ONLY_BIT_EXT = 0x00800000ULL;
// Provided by VK_KHR_extended_flags with VK_EXT_opacity_micromap, VK_EXT_opacity_micromap with VK_KHR_maintenance5 or VK_VERSION_1_4
static const VkBufferUsageFlagBits2 VK_BUFFER_USAGE_2_MICROMAP_STORAGE_BIT_EXT = 0x01000000ULL;
// Provided by VK_KHR_extended_flags, VK_KHR_maintenance5
static const VkBufferUsageFlagBits2 VK_BUFFER_USAGE_2_TRANSFER_SRC_BIT_KHR = 0x00000001ULL;
// Provided by VK_KHR_extended_flags, VK_KHR_maintenance5
static const VkBufferUsageFlagBits2 VK_BUFFER_USAGE_2_TRANSFER_DST_BIT_KHR = 0x00000002ULL;
// Provided by VK_KHR_extended_flags, VK_KHR_maintenance5
static const VkBufferUsageFlagBits2 VK_BUFFER_USAGE_2_UNIFORM_TEXEL_BUFFER_BIT_KHR = 0x00000004ULL;
// Provided by VK_KHR_extended_flags, VK_KHR_maintenance5
static const VkBufferUsageFlagBits2 VK_BUFFER_USAGE_2_STORAGE_TEXEL_BUFFER_BIT_KHR = 0x00000008ULL;
// Provided by VK_KHR_extended_flags, VK_KHR_maintenance5
static const VkBufferUsageFlagBits2 VK_BUFFER_USAGE_2_UNIFORM_BUFFER_BIT_KHR = 0x00000010ULL;
// Provided by VK_KHR_extended_flags, VK_KHR_maintenance5
static const VkBufferUsageFlagBits2 VK_BUFFER_USAGE_2_STORAGE_BUFFER_BIT_KHR = 0x00000020ULL;
// Provided by VK_KHR_extended_flags, VK_KHR_maintenance5
static const VkBufferUsageFlagBits2 VK_BUFFER_USAGE_2_INDEX_BUFFER_BIT_KHR = 0x00000040ULL;
// Provided by VK_KHR_extended_flags, VK_KHR_maintenance5
static const VkBufferUsageFlagBits2 VK_BUFFER_USAGE_2_VERTEX_BUFFER_BIT_KHR = 0x00000080ULL;
// Provided by VK_KHR_extended_flags, VK_KHR_maintenance5
static const VkBufferUsageFlagBits2 VK_BUFFER_USAGE_2_INDIRECT_BUFFER_BIT_KHR = 0x00000100ULL;
// Provided by VK_KHR_extended_flags with VK_EXT_conditional_rendering, VK_KHR_maintenance5 with VK_EXT_conditional_rendering
static const VkBufferUsageFlagBits2 VK_BUFFER_USAGE_2_CONDITIONAL_RENDERING_BIT_EXT = 0x00000200ULL;
// Provided by VK_KHR_extended_flags with VK_KHR_ray_tracing_pipeline, VK_KHR_maintenance5 with VK_KHR_ray_tracing_pipeline
static const VkBufferUsageFlagBits2 VK_BUFFER_USAGE_2_SHADER_BINDING_TABLE_BIT_KHR = 0x00000400ULL;
// Provided by VK_KHR_maintenance5 with VK_NV_ray_tracing
static const VkBufferUsageFlagBits2 VK_BUFFER_USAGE_2_RAY_TRACING_BIT_NV = 0x00000400ULL;
// Provided by VK_KHR_extended_flags with VK_EXT_transform_feedback, VK_KHR_maintenance5 with VK_EXT_transform_feedback
static const VkBufferUsageFlagBits2 VK_BUFFER_USAGE_2_TRANSFORM_FEEDBACK_BUFFER_BIT_EXT = 0x00000800ULL;
// Provided by VK_KHR_extended_flags with VK_EXT_transform_feedback, VK_KHR_maintenance5 with VK_EXT_transform_feedback
static const VkBufferUsageFlagBits2 VK_BUFFER_USAGE_2_TRANSFORM_FEEDBACK_COUNTER_BUFFER_BIT_EXT = 0x00001000ULL;
// Provided by VK_KHR_extended_flags with VK_KHR_video_decode_queue, VK_KHR_maintenance5 with VK_KHR_video_decode_queue
static const VkBufferUsageFlagBits2 VK_BUFFER_USAGE_2_VIDEO_DECODE_SRC_BIT_KHR = 0x00002000ULL;
// Provided by VK_KHR_extended_flags with VK_KHR_video_decode_queue, VK_KHR_maintenance5 with VK_KHR_video_decode_queue
static const VkBufferUsageFlagBits2 VK_BUFFER_USAGE_2_VIDEO_DECODE_DST_BIT_KHR = 0x00004000ULL;
// Provided by VK_KHR_extended_flags with VK_KHR_video_encode_queue, VK_KHR_maintenance5 with VK_KHR_video_encode_queue
static const VkBufferUsageFlagBits2 VK_BUFFER_USAGE_2_VIDEO_ENCODE_DST_BIT_KHR = 0x00008000ULL;
// Provided by VK_KHR_extended_flags with VK_KHR_video_encode_queue, VK_KHR_maintenance5 with VK_KHR_video_encode_queue
static const VkBufferUsageFlagBits2 VK_BUFFER_USAGE_2_VIDEO_ENCODE_SRC_BIT_KHR = 0x00010000ULL;
// Provided by VK_KHR_extended_flags with VK_VERSION_1_2 or VK_KHR_buffer_device_address or VK_EXT_buffer_device_address, VK_KHR_maintenance5 with VK_VERSION_1_2 or VK_KHR_buffer_device_address or VK_EXT_buffer_device_address
static const VkBufferUsageFlagBits2 VK_BUFFER_USAGE_2_SHADER_DEVICE_ADDRESS_BIT_KHR = 0x00020000ULL;
// Provided by VK_KHR_acceleration_structure with VK_KHR_extended_flags, VK_KHR_acceleration_structure with VK_KHR_maintenance5
static const VkBufferUsageFlagBits2 VK_BUFFER_USAGE_2_ACCELERATION_STRUCTURE_BUILD_INPUT_READ_ONLY_BIT_KHR = 0x00080000ULL;
// Provided by VK_KHR_acceleration_structure with VK_KHR_extended_flags, VK_KHR_acceleration_structure with VK_KHR_maintenance5
static const VkBufferUsageFlagBits2 VK_BUFFER_USAGE_2_ACCELERATION_STRUCTURE_STORAGE_BIT_KHR = 0x00100000ULL;
// Provided by VK_KHR_extended_flags with VK_EXT_descriptor_buffer, VK_KHR_maintenance5 with VK_EXT_descriptor_buffer
static const VkBufferUsageFlagBits2 VK_BUFFER_USAGE_2_SAMPLER_DESCRIPTOR_BUFFER_BIT_EXT = 0x00200000ULL;
// Provided by VK_KHR_extended_flags with VK_EXT_descriptor_buffer, VK_KHR_maintenance5 with VK_EXT_descriptor_buffer
static const VkBufferUsageFlagBits2 VK_BUFFER_USAGE_2_RESOURCE_DESCRIPTOR_BUFFER_BIT_EXT = 0x00400000ULL;
// Provided by VK_KHR_extended_flags with VK_EXT_descriptor_buffer, VK_KHR_maintenance5 with VK_EXT_descriptor_buffer
static const VkBufferUsageFlagBits2 VK_BUFFER_USAGE_2_PUSH_DESCRIPTORS_DESCRIPTOR_BUFFER_BIT_EXT = 0x04000000ULL;
// Provided by VK_AMDX_dense_geometry_format
#ifdef VK_ENABLE_BETA_EXTENSIONS
static const VkBufferUsageFlagBits2 VK_BUFFER_USAGE_2_COMPRESSED_DATA_DGF1_BIT_AMDX = 0x200000000ULL;
#endif
// Provided by VK_ARM_data_graph
static const VkBufferUsageFlagBits2 VK_BUFFER_USAGE_2_DATA_GRAPH_FOREIGN_DESCRIPTOR_BIT_ARM = 0x20000000ULL;
// Provided by VK_QCOM_tile_memory_heap
static const VkBufferUsageFlagBits2 VK_BUFFER_USAGE_2_TILE_MEMORY_BIT_QCOM = 0x08000000ULL;
// Provided by VK_EXT_memory_decompression
static const VkBufferUsageFlagBits2 VK_BUFFER_USAGE_2_MEMORY_DECOMPRESSION_BIT_EXT = 0x100000000ULL;
// Provided by VK_EXT_device_generated_commands
static const VkBufferUsageFlagBits2 VK_BUFFER_USAGE_2_PREPROCESS_BUFFER_BIT_EXT = 0x80000000ULL;
```

```c
// Provided by VK_KHR_extended_flags, VK_KHR_maintenance5
// Equivalent to VkBufferUsageFlagBits2
typedef VkBufferUsageFlagBits2 VkBufferUsageFlagBits2KHR;
```

## Description

- [VK\_BUFFER\_USAGE\_2\_TRANSFER\_SRC\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferUsageFlagBits2KHR.html) specifies that the buffer **can** be used as the source of a *transfer command* (see the definition of [VK\_PIPELINE\_STAGE\_TRANSFER\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits.html)).
- [VK\_BUFFER\_USAGE\_2\_TRANSFER\_DST\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferUsageFlagBits2KHR.html) specifies that the buffer **can** be used as the destination of a transfer command.
- [VK\_BUFFER\_USAGE\_2\_UNIFORM\_TEXEL\_BUFFER\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferUsageFlagBits2KHR.html) specifies that the buffer **can** be used to create a `VkBufferView` suitable for occupying a `VkDescriptorSet` slot of type [VK\_DESCRIPTOR\_TYPE\_UNIFORM\_TEXEL\_BUFFER](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorType.html).
- [VK\_BUFFER\_USAGE\_2\_STORAGE\_TEXEL\_BUFFER\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferUsageFlagBits2KHR.html) specifies that the buffer **can** be used to create a `VkBufferView` suitable for occupying a `VkDescriptorSet` slot of type [VK\_DESCRIPTOR\_TYPE\_STORAGE\_TEXEL\_BUFFER](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorType.html).
- [VK\_BUFFER\_USAGE\_2\_UNIFORM\_BUFFER\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferUsageFlagBits2KHR.html) specifies that the buffer **can** be used in a `VkDescriptorBufferInfo` suitable for occupying a `VkDescriptorSet` slot either of type [VK\_DESCRIPTOR\_TYPE\_UNIFORM\_BUFFER](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorType.html) or [VK\_DESCRIPTOR\_TYPE\_UNIFORM\_BUFFER\_DYNAMIC](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorType.html).
- [VK\_BUFFER\_USAGE\_2\_STORAGE\_BUFFER\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferUsageFlagBits2KHR.html) specifies that the buffer **can** be used in a `VkDescriptorBufferInfo` suitable for occupying a `VkDescriptorSet` slot either of type [VK\_DESCRIPTOR\_TYPE\_STORAGE\_BUFFER](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorType.html) or [VK\_DESCRIPTOR\_TYPE\_STORAGE\_BUFFER\_DYNAMIC](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorType.html).
- [VK\_BUFFER\_USAGE\_2\_INDEX\_BUFFER\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferUsageFlagBits2KHR.html) specifies that the buffer is suitable for passing as the `buffer` parameter to [vkCmdBindIndexBuffer2](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdBindIndexBuffer2.html) and [vkCmdBindIndexBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdBindIndexBuffer.html).
- [VK\_BUFFER\_USAGE\_2\_VERTEX\_BUFFER\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferUsageFlagBits2KHR.html) specifies that the buffer is suitable for passing as an element of the `pBuffers` array to [vkCmdBindVertexBuffers](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdBindVertexBuffers.html).
- [VK\_BUFFER\_USAGE\_2\_INDIRECT\_BUFFER\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferUsageFlagBits2KHR.html) specifies that the buffer is suitable for passing as the `buffer` parameter to [vkCmdDrawIndirect](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdDrawIndirect.html), [vkCmdDrawIndexedIndirect](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdDrawIndexedIndirect.html), [vkCmdDrawMeshTasksIndirectNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdDrawMeshTasksIndirectNV.html), [vkCmdDrawMeshTasksIndirectCountNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdDrawMeshTasksIndirectCountNV.html), `vkCmdDrawMeshTasksIndirectEXT`, `vkCmdDrawMeshTasksIndirectCountEXT`, [vkCmdDrawClusterIndirectHUAWEI](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdDrawClusterIndirectHUAWEI.html), or [vkCmdDispatchIndirect](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdDispatchIndirect.html). It is also suitable for passing as the `buffer` member of `VkIndirectCommandsStreamNV`, or `sequencesCountBuffer` or `sequencesIndexBuffer` or `preprocessedBuffer` member of `VkGeneratedCommandsInfoNV`. It is also suitable for passing as the underlying buffer of either the `preprocessAddress` or `sequenceCountAddress` members of `VkGeneratedCommandsInfoEXT`.
- [VK\_BUFFER\_USAGE\_2\_CONDITIONAL\_RENDERING\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferUsageFlagBits2KHR.html) specifies that the buffer is suitable for passing as the `buffer` parameter to [vkCmdBeginConditionalRenderingEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdBeginConditionalRenderingEXT.html).
- [VK\_BUFFER\_USAGE\_2\_TRANSFORM\_FEEDBACK\_BUFFER\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferUsageFlagBits2KHR.html) specifies that the buffer is suitable for using for binding as a transform feedback buffer with [vkCmdBindTransformFeedbackBuffers2EXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdBindTransformFeedbackBuffers2EXT.html) or [vkCmdBindTransformFeedbackBuffersEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdBindTransformFeedbackBuffersEXT.html).
- [VK\_BUFFER\_USAGE\_2\_TRANSFORM\_FEEDBACK\_COUNTER\_BUFFER\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferUsageFlagBits2KHR.html) specifies that the buffer is suitable for using as a counter buffer with [vkCmdBeginTransformFeedback2EXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdBeginTransformFeedback2EXT.html), [vkCmdEndTransformFeedback2EXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdEndTransformFeedback2EXT.html), [vkCmdBeginTransformFeedbackEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdBeginTransformFeedbackEXT.html), and [vkCmdEndTransformFeedbackEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdEndTransformFeedbackEXT.html).
- [VK\_BUFFER\_USAGE\_2\_SAMPLER\_DESCRIPTOR\_BUFFER\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferUsageFlagBits2KHR.html) specifies that the buffer is suitable to contain sampler and combined image sampler descriptors when bound as a descriptor buffer. Buffers containing combined image sampler descriptors **must** also specify [VK\_BUFFER\_USAGE\_2\_RESOURCE\_DESCRIPTOR\_BUFFER\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferUsageFlagBits2KHR.html).
- [VK\_BUFFER\_USAGE\_2\_RESOURCE\_DESCRIPTOR\_BUFFER\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferUsageFlagBits2KHR.html) specifies that the buffer is suitable to contain resource descriptors when bound as a descriptor buffer.
- [VK\_BUFFER\_USAGE\_2\_PUSH\_DESCRIPTORS\_DESCRIPTOR\_BUFFER\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferUsageFlagBits2KHR.html) specifies that the buffer, when bound, **can** be used by the implementation to support push descriptors when using descriptor buffers.
- [VK\_BUFFER\_USAGE\_2\_TILE\_MEMORY\_BIT\_QCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferUsageFlagBits2KHR.html) specifies that the buffer **can** be bound to `VkDeviceMemory` allocated from a [VkMemoryHeap](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryHeap.html) with the [VK\_MEMORY\_HEAP\_TILE\_MEMORY\_BIT\_QCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkMemoryHeapFlagBits.html) property.
- [VK\_BUFFER\_USAGE\_2\_RAY\_TRACING\_BIT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferUsageFlagBits2KHR.html) specifies that the buffer is suitable for use in [vkCmdTraceRaysNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdTraceRaysNV.html).
- [VK\_BUFFER\_USAGE\_2\_SHADER\_BINDING\_TABLE\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferUsageFlagBits2KHR.html) specifies that the buffer is suitable for use as a [Shader Binding Table](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#shader-binding-table).
- [VK\_BUFFER\_USAGE\_2\_ACCELERATION\_STRUCTURE\_BUILD\_INPUT\_READ\_ONLY\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferUsageFlagBits2KHR.html) specifies that the buffer is suitable for use as a read-only input to an [acceleration structure build](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#acceleration-structure-building).
- [VK\_BUFFER\_USAGE\_2\_ACCELERATION\_STRUCTURE\_STORAGE\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferUsageFlagBits2KHR.html) specifies that the buffer is suitable for storage space for a [VkAccelerationStructureKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureKHR.html).
- [VK\_BUFFER\_USAGE\_2\_SHADER\_DEVICE\_ADDRESS\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferUsageFlagBits2KHR.html) specifies that the buffer **can** be used to retrieve a buffer device address via [vkGetBufferDeviceAddress](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetBufferDeviceAddress.html) and use that address to access the buffer’s memory from a shader.
- [VK\_BUFFER\_USAGE\_2\_VIDEO\_DECODE\_SRC\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferUsageFlagBits2KHR.html) specifies that the buffer **can** be used as the source video bitstream buffer in a [video decode operation](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#video-decode-operations).
- [VK\_BUFFER\_USAGE\_2\_VIDEO\_DECODE\_DST\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferUsageFlagBits2KHR.html) is reserved for future use.
- [VK\_BUFFER\_USAGE\_2\_VIDEO\_ENCODE\_DST\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferUsageFlagBits2KHR.html) specifies that the buffer **can** be used as the destination video bitstream buffer in a [video encode operation](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#video-encode-operations).
- [VK\_BUFFER\_USAGE\_2\_VIDEO\_ENCODE\_SRC\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferUsageFlagBits2KHR.html) is reserved for future use.
- [VK\_BUFFER\_USAGE\_2\_EXECUTION\_GRAPH\_SCRATCH\_BIT\_AMDX](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferUsageFlagBits2KHR.html) specifies that the buffer **can** be used as scratch memory for [execution graph dispatch](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#executiongraphs).
- [VK\_BUFFER\_USAGE\_2\_PREPROCESS\_BUFFER\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferUsageFlagBits2KHR.html) specifies that the buffer **can** be used as a preprocess buffer for [Device-Generated Commands](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#device-generated-commands).
- [VK\_BUFFER\_USAGE\_2\_MICROMAP\_BUILD\_INPUT\_READ\_ONLY\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferUsageFlagBits2KHR.html) specifies that the buffer **can** be used as a [read-only](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#micromap-building) [VkMicromapEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMicromapEXT.html) build input, which includes the `data` and `triangleArray` parameters.
- [VK\_BUFFER\_USAGE\_2\_MICROMAP\_STORAGE\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferUsageFlagBits2KHR.html) specifies that the buffer **can** be used to [create](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#resources-micromaps) [VkMicromapEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMicromapEXT.html) objects.
- [VK\_BUFFER\_USAGE\_2\_COMPRESSED\_DATA\_DGF1\_BIT\_AMDX](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferUsageFlagBits2KHR.html) specifies that the buffer is suitable as storage space for [Dense Geometry Format](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#dense-geometry-format) data.
- [VK\_BUFFER\_USAGE\_2\_DATA\_GRAPH\_FOREIGN\_DESCRIPTOR\_BIT\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferUsageFlagBits2KHR.html) specifies that the buffer is suitable to contain resource descriptors when bound as a descriptor buffer in command buffers allocated from a command pool that **can** target foreign [data graph processing engines](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#graphs-processing-engines).
- [VK\_BUFFER\_USAGE\_2\_MEMORY\_DECOMPRESSION\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferUsageFlagBits2KHR.html) specifies that the buffer **can** be used as a destination buffer in [memory decompression](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#memory-decompression).
- [VK\_BUFFER\_USAGE\_2\_DESCRIPTOR\_HEAP\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferUsageFlagBits2KHR.html) specifies that the buffer **can** be used as a [descriptor heap](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#descriptorheaps).

## See Also

[VK\_KHR\_extended\_flags](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_extended_flags.html), [VK\_KHR\_maintenance5](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_maintenance5.html), [VK\_VERSION\_1\_4](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_4.html), [VkBufferUsageFlags2](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferUsageFlags2.html)
