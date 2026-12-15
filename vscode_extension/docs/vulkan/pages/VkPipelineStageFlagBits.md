[**VkPipelineStageFlagBits**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits.html) — Bitmask specifying pipeline stages

Bits which **can** be set in a [VkPipelineStageFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlags.html) mask, specifying stages of execution, are:

> This functionality is superseded by [VkPipelineStageFlagBits2](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#VkPipelineStageFlagBits2). See [Legacy Functionality](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#deprecation-sync2) for more information.

```c
// Provided by VK_VERSION_1_0
typedef enum VkPipelineStageFlagBits {
    VK_PIPELINE_STAGE_TOP_OF_PIPE_BIT = 0x00000001,
    VK_PIPELINE_STAGE_DRAW_INDIRECT_BIT = 0x00000002,
    VK_PIPELINE_STAGE_VERTEX_INPUT_BIT = 0x00000004,
    VK_PIPELINE_STAGE_VERTEX_SHADER_BIT = 0x00000008,
    VK_PIPELINE_STAGE_TESSELLATION_CONTROL_SHADER_BIT = 0x00000010,
    VK_PIPELINE_STAGE_TESSELLATION_EVALUATION_SHADER_BIT = 0x00000020,
    VK_PIPELINE_STAGE_GEOMETRY_SHADER_BIT = 0x00000040,
    VK_PIPELINE_STAGE_FRAGMENT_SHADER_BIT = 0x00000080,
    VK_PIPELINE_STAGE_EARLY_FRAGMENT_TESTS_BIT = 0x00000100,
    VK_PIPELINE_STAGE_LATE_FRAGMENT_TESTS_BIT = 0x00000200,
    VK_PIPELINE_STAGE_COLOR_ATTACHMENT_OUTPUT_BIT = 0x00000400,
    VK_PIPELINE_STAGE_COMPUTE_SHADER_BIT = 0x00000800,
    VK_PIPELINE_STAGE_TRANSFER_BIT = 0x00001000,
    VK_PIPELINE_STAGE_BOTTOM_OF_PIPE_BIT = 0x00002000,
    VK_PIPELINE_STAGE_HOST_BIT = 0x00004000,
    VK_PIPELINE_STAGE_ALL_GRAPHICS_BIT = 0x00008000,
    VK_PIPELINE_STAGE_ALL_COMMANDS_BIT = 0x00010000,
  // Provided by VK_VERSION_1_3
    VK_PIPELINE_STAGE_NONE = 0,
  // Provided by VK_EXT_transform_feedback
    VK_PIPELINE_STAGE_TRANSFORM_FEEDBACK_BIT_EXT = 0x01000000,
  // Provided by VK_EXT_conditional_rendering
    VK_PIPELINE_STAGE_CONDITIONAL_RENDERING_BIT_EXT = 0x00040000,
  // Provided by VK_KHR_acceleration_structure
    VK_PIPELINE_STAGE_ACCELERATION_STRUCTURE_BUILD_BIT_KHR = 0x02000000,
  // Provided by VK_KHR_ray_tracing_pipeline
    VK_PIPELINE_STAGE_RAY_TRACING_SHADER_BIT_KHR = 0x00200000,
  // Provided by VK_EXT_fragment_density_map
    VK_PIPELINE_STAGE_FRAGMENT_DENSITY_PROCESS_BIT_EXT = 0x00800000,
  // Provided by VK_KHR_fragment_shading_rate
    VK_PIPELINE_STAGE_FRAGMENT_SHADING_RATE_ATTACHMENT_BIT_KHR = 0x00400000,
  // Provided by VK_EXT_mesh_shader
    VK_PIPELINE_STAGE_TASK_SHADER_BIT_EXT = 0x00080000,
  // Provided by VK_EXT_mesh_shader
    VK_PIPELINE_STAGE_MESH_SHADER_BIT_EXT = 0x00100000,
  // Provided by VK_EXT_device_generated_commands
    VK_PIPELINE_STAGE_COMMAND_PREPROCESS_BIT_EXT = 0x00020000,
  // Provided by VK_NV_shading_rate_image
    VK_PIPELINE_STAGE_SHADING_RATE_IMAGE_BIT_NV = VK_PIPELINE_STAGE_FRAGMENT_SHADING_RATE_ATTACHMENT_BIT_KHR,
  // Provided by VK_NV_ray_tracing
    VK_PIPELINE_STAGE_RAY_TRACING_SHADER_BIT_NV = VK_PIPELINE_STAGE_RAY_TRACING_SHADER_BIT_KHR,
  // Provided by VK_NV_ray_tracing
    VK_PIPELINE_STAGE_ACCELERATION_STRUCTURE_BUILD_BIT_NV = VK_PIPELINE_STAGE_ACCELERATION_STRUCTURE_BUILD_BIT_KHR,
  // Provided by VK_NV_mesh_shader
    VK_PIPELINE_STAGE_TASK_SHADER_BIT_NV = VK_PIPELINE_STAGE_TASK_SHADER_BIT_EXT,
  // Provided by VK_NV_mesh_shader
    VK_PIPELINE_STAGE_MESH_SHADER_BIT_NV = VK_PIPELINE_STAGE_MESH_SHADER_BIT_EXT,
  // Provided by VK_NV_device_generated_commands
    VK_PIPELINE_STAGE_COMMAND_PREPROCESS_BIT_NV = VK_PIPELINE_STAGE_COMMAND_PREPROCESS_BIT_EXT,
  // Provided by VK_KHR_synchronization2
    VK_PIPELINE_STAGE_NONE_KHR = VK_PIPELINE_STAGE_NONE,
} VkPipelineStageFlagBits;
```

## Description

These values all have the same meaning as the equivalently named values for [VkPipelineStageFlags2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlags2.html).

- [VK\_PIPELINE\_STAGE\_NONE](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits.html) specifies no stages of execution.
- [VK\_PIPELINE\_STAGE\_DRAW\_INDIRECT\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits.html) specifies the stage of the pipeline where `VkDrawIndirect*` / `VkDispatchIndirect*` / `VkTraceRaysIndirect*` data structures are consumed. This stage also includes reading commands written by [vkCmdPreprocessGeneratedCommandsNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdPreprocessGeneratedCommandsNV.html). This stage also includes reading commands written by [vkCmdPreprocessGeneratedCommandsEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdPreprocessGeneratedCommandsEXT.html).
- [VK\_PIPELINE\_STAGE\_TASK\_SHADER\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits.html) specifies the task shader stage.
- [VK\_PIPELINE\_STAGE\_MESH\_SHADER\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits.html) specifies the mesh shader stage.
- [VK\_PIPELINE\_STAGE\_VERTEX\_INPUT\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits.html) specifies the stage of the pipeline where vertex and index buffers are consumed.
- [VK\_PIPELINE\_STAGE\_VERTEX\_SHADER\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits.html) specifies the vertex shader stage.
- [VK\_PIPELINE\_STAGE\_TESSELLATION\_CONTROL\_SHADER\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits.html) specifies the tessellation control shader stage.
- [VK\_PIPELINE\_STAGE\_TESSELLATION\_EVALUATION\_SHADER\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits.html) specifies the tessellation evaluation shader stage.
- [VK\_PIPELINE\_STAGE\_GEOMETRY\_SHADER\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits.html) specifies the geometry shader stage.
- [VK\_PIPELINE\_STAGE\_FRAGMENT\_SHADER\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits.html) specifies the fragment shader stage.
- [VK\_PIPELINE\_STAGE\_EARLY\_FRAGMENT\_TESTS\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits.html) specifies the stage of the pipeline where early fragment tests (depth and stencil tests before fragment shading) are performed. This stage also includes [render pass load operations](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#renderpass-load-operations) for framebuffer attachments with a depth/stencil format.
- [VK\_PIPELINE\_STAGE\_LATE\_FRAGMENT\_TESTS\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits.html) specifies the stage of the pipeline where late fragment tests (depth and stencil tests after fragment shading) are performed. This stage also includes [render pass store operations](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#renderpass-store-operations) for framebuffer attachments with a depth/stencil format.
- [VK\_PIPELINE\_STAGE\_COLOR\_ATTACHMENT\_OUTPUT\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits.html) specifies the stage of the pipeline after blending where the final color values are output from the pipeline. This stage includes [blending](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#framebuffer-blending), [logic operations](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#framebuffer-logicop), render pass [load](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#renderpass-load-operations) and [store](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#renderpass-store-operations) operations for color attachments, [render pass multisample resolve operations](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#renderpass-resolve-operations), and [vkCmdClearAttachments](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdClearAttachments.html).
- [VK\_PIPELINE\_STAGE\_COMPUTE\_SHADER\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits.html) specifies the execution of a compute shader.
- [VK\_PIPELINE\_STAGE\_TRANSFER\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits.html) specifies the following commands:

  - All [copy commands](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#copies), including [vkCmdCopyQueryPoolResults](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdCopyQueryPoolResults.html)
  - [vkCmdBlitImage2](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdBlitImage2.html) and [vkCmdBlitImage](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdBlitImage.html)
  - [vkCmdResolveImage2](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdResolveImage2.html) and [vkCmdResolveImage](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdResolveImage.html)
  - All [clear commands](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#clears), with the exception of [vkCmdClearAttachments](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdClearAttachments.html)
- [VK\_PIPELINE\_STAGE\_HOST\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits.html) specifies a pseudo-stage indicating execution on the host of reads/writes of device memory. This stage is not invoked by any commands recorded in a command buffer.
- [VK\_PIPELINE\_STAGE\_ACCELERATION\_STRUCTURE\_BUILD\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits.html) specifies the execution of [vkCmdBuildAccelerationStructureNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdBuildAccelerationStructureNV.html), [vkCmdCopyAccelerationStructureNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdCopyAccelerationStructureNV.html), [vkCmdWriteAccelerationStructuresPropertiesNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdWriteAccelerationStructuresPropertiesNV.html) , [vkCmdBuildAccelerationStructuresKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdBuildAccelerationStructuresKHR.html), [vkCmdBuildAccelerationStructuresIndirectKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdBuildAccelerationStructuresIndirectKHR.html), [vkCmdCopyAccelerationStructureKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdCopyAccelerationStructureKHR.html), [vkCmdCopyAccelerationStructureToMemoryKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdCopyAccelerationStructureToMemoryKHR.html), [vkCmdCopyMemoryToAccelerationStructureKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdCopyMemoryToAccelerationStructureKHR.html), and [vkCmdWriteAccelerationStructuresPropertiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdWriteAccelerationStructuresPropertiesKHR.html).
- [VK\_PIPELINE\_STAGE\_RAY\_TRACING\_SHADER\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits.html) specifies the execution of the ray tracing shader stages, via [vkCmdTraceRaysNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdTraceRaysNV.html) , [vkCmdTraceRaysKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdTraceRaysKHR.html), or [vkCmdTraceRaysIndirectKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdTraceRaysIndirectKHR.html)
- [VK\_PIPELINE\_STAGE\_2\_MEMORY\_DECOMPRESSION\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits2KHR.html) specifies the execution of decompression commands with [vkCmdDecompressMemoryEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdDecompressMemoryEXT.html) and [vkCmdDecompressMemoryIndirectCountEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdDecompressMemoryIndirectCountEXT.html).
- [VK\_PIPELINE\_STAGE\_ALL\_GRAPHICS\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits.html) specifies the execution of all graphics pipeline stages, and is equivalent to the logical OR of:

  - [VK\_PIPELINE\_STAGE\_DRAW\_INDIRECT\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits.html)
  - [VK\_PIPELINE\_STAGE\_TASK\_SHADER\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits.html)
  - [VK\_PIPELINE\_STAGE\_MESH\_SHADER\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits.html)
  - [VK\_PIPELINE\_STAGE\_VERTEX\_INPUT\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits.html)
  - [VK\_PIPELINE\_STAGE\_VERTEX\_SHADER\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits.html)
  - [VK\_PIPELINE\_STAGE\_TESSELLATION\_CONTROL\_SHADER\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits.html)
  - [VK\_PIPELINE\_STAGE\_TESSELLATION\_EVALUATION\_SHADER\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits.html)
  - [VK\_PIPELINE\_STAGE\_GEOMETRY\_SHADER\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits.html)
  - [VK\_PIPELINE\_STAGE\_FRAGMENT\_SHADER\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits.html)
  - [VK\_PIPELINE\_STAGE\_EARLY\_FRAGMENT\_TESTS\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits.html)
  - [VK\_PIPELINE\_STAGE\_LATE\_FRAGMENT\_TESTS\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits.html)
  - [VK\_PIPELINE\_STAGE\_COLOR\_ATTACHMENT\_OUTPUT\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits.html)
  - [VK\_PIPELINE\_STAGE\_CONDITIONAL\_RENDERING\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits.html)
  - [VK\_PIPELINE\_STAGE\_TRANSFORM\_FEEDBACK\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits.html)
  - [VK\_PIPELINE\_STAGE\_FRAGMENT\_SHADING\_RATE\_ATTACHMENT\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits.html)
  - [VK\_PIPELINE\_STAGE\_FRAGMENT\_DENSITY\_PROCESS\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits.html)
- [VK\_PIPELINE\_STAGE\_ALL\_COMMANDS\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits.html) specifies all operations performed by all commands supported on the queue it is used with.
- [VK\_PIPELINE\_STAGE\_CONDITIONAL\_RENDERING\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits.html) specifies the stage of the pipeline where the predicate of conditional rendering is consumed.
- [VK\_PIPELINE\_STAGE\_TRANSFORM\_FEEDBACK\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits.html) specifies the stage of the pipeline where vertex attribute output values are written to the transform feedback buffers.
- [VK\_PIPELINE\_STAGE\_COMMAND\_PREPROCESS\_BIT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits.html) specifies the stage of the pipeline where device-side preprocessing for generated commands via [vkCmdPreprocessGeneratedCommandsNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdPreprocessGeneratedCommandsNV.html) is handled.
- [VK\_PIPELINE\_STAGE\_COMMAND\_PREPROCESS\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits.html) specifies the stage of the pipeline where device-side preprocessing for generated commands via [vkCmdPreprocessGeneratedCommandsEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdPreprocessGeneratedCommandsEXT.html) is handled.
- [VK\_PIPELINE\_STAGE\_FRAGMENT\_SHADING\_RATE\_ATTACHMENT\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits.html) specifies the stage of the pipeline where the [fragment shading rate attachment](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#primsrast-fragment-shading-rate-attachment) or [shading rate image](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#primsrast-shading-rate-image) is read to determine the fragment shading rate for portions of a rasterized primitive.
- [VK\_PIPELINE\_STAGE\_FRAGMENT\_DENSITY\_PROCESS\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits.html) specifies the stage of the pipeline where the fragment density map is read to [generate the fragment areas](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#fragmentdensitymapops).
- [VK\_PIPELINE\_STAGE\_TOP\_OF\_PIPE\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits.html) is equivalent to [VK\_PIPELINE\_STAGE\_ALL\_COMMANDS\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits.html) with [VkAccessFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlags.html) set to `0` when specified in the second synchronization scope, but specifies no stage of execution when specified in the first scope.
- [VK\_PIPELINE\_STAGE\_BOTTOM\_OF\_PIPE\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits.html) is equivalent to [VK\_PIPELINE\_STAGE\_ALL\_COMMANDS\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlagBits.html) with [VkAccessFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccessFlags.html) set to `0` when specified in the first synchronization scope, but specifies no stage of execution when specified in the second scope.

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VkCheckpointDataNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkCheckpointDataNV.html), [VkPipelineStageFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineStageFlags.html), [vkCmdWriteBufferMarkerAMD](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdWriteBufferMarkerAMD.html), [vkCmdWriteTimestamp](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdWriteTimestamp.html)
