[**VkPipelineCreateFlagBits2**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCreateFlagBits2.html) — Bitmask controlling how a pipeline is created

Bits which **can** be set in [VkPipelineCreateFlags2CreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCreateFlags2CreateInfo.html)::`flags`, specifying how a pipeline is created, are:

```c
// Provided by VK_VERSION_1_4
// Flag bits for VkPipelineCreateFlagBits2
typedef VkFlags64 VkPipelineCreateFlagBits2;
static const VkPipelineCreateFlagBits2 VK_PIPELINE_CREATE_2_DISABLE_OPTIMIZATION_BIT = 0x00000001ULL;
static const VkPipelineCreateFlagBits2 VK_PIPELINE_CREATE_2_ALLOW_DERIVATIVES_BIT = 0x00000002ULL;
static const VkPipelineCreateFlagBits2 VK_PIPELINE_CREATE_2_DERIVATIVE_BIT = 0x00000004ULL;
static const VkPipelineCreateFlagBits2 VK_PIPELINE_CREATE_2_VIEW_INDEX_FROM_DEVICE_INDEX_BIT = 0x00000008ULL;
static const VkPipelineCreateFlagBits2 VK_PIPELINE_CREATE_2_DISPATCH_BASE_BIT = 0x00000010ULL;
static const VkPipelineCreateFlagBits2 VK_PIPELINE_CREATE_2_FAIL_ON_PIPELINE_COMPILE_REQUIRED_BIT = 0x00000100ULL;
static const VkPipelineCreateFlagBits2 VK_PIPELINE_CREATE_2_EARLY_RETURN_ON_FAILURE_BIT = 0x00000200ULL;
static const VkPipelineCreateFlagBits2 VK_PIPELINE_CREATE_2_NO_PROTECTED_ACCESS_BIT = 0x08000000ULL;
static const VkPipelineCreateFlagBits2 VK_PIPELINE_CREATE_2_PROTECTED_ACCESS_ONLY_BIT = 0x40000000ULL;
// Provided by VK_AMDX_shader_enqueue with VK_VERSION_1_4 or VK_KHR_extended_flags or VK_KHR_maintenance5
#ifdef VK_ENABLE_BETA_EXTENSIONS
static const VkPipelineCreateFlagBits2 VK_PIPELINE_CREATE_2_EXECUTION_GRAPH_BIT_AMDX = 0x100000000ULL;
#endif
// Provided by VK_EXT_descriptor_heap
static const VkPipelineCreateFlagBits2 VK_PIPELINE_CREATE_2_DESCRIPTOR_HEAP_BIT_EXT = 0x1000000000ULL;
// Provided by VK_KHR_ray_tracing_pipeline
static const VkPipelineCreateFlagBits2 VK_PIPELINE_CREATE_2_RAY_TRACING_SKIP_BUILT_IN_PRIMITIVES_BIT_KHR = 0x00001000ULL;
// Provided by VK_KHR_extended_flags with VK_EXT_opacity_micromap, VK_EXT_opacity_micromap with VK_KHR_maintenance5 or VK_VERSION_1_4
static const VkPipelineCreateFlagBits2 VK_PIPELINE_CREATE_2_RAY_TRACING_OPACITY_MICROMAP_BIT_EXT = 0x01000000ULL;
// Provided by VK_NV_ray_tracing_linear_swept_spheres
static const VkPipelineCreateFlagBits2 VK_PIPELINE_CREATE_2_RAY_TRACING_ALLOW_SPHERES_AND_LINEAR_SWEPT_SPHERES_BIT_NV = 0x200000000ULL;
// Provided by VK_EXT_legacy_dithering with (VK_KHR_dynamic_rendering or VK_VERSION_1_3) and (VK_VERSION_1_4 or VK_KHR_extended_flags or VK_KHR_maintenance5)
static const VkPipelineCreateFlagBits2 VK_PIPELINE_CREATE_2_ENABLE_LEGACY_DITHERING_BIT_EXT = 0x400000000ULL;
// Provided by VK_KHR_extended_flags, VK_KHR_maintenance5
static const VkPipelineCreateFlagBits2 VK_PIPELINE_CREATE_2_DISABLE_OPTIMIZATION_BIT_KHR = 0x00000001ULL;
// Provided by VK_KHR_extended_flags, VK_KHR_maintenance5
static const VkPipelineCreateFlagBits2 VK_PIPELINE_CREATE_2_ALLOW_DERIVATIVES_BIT_KHR = 0x00000002ULL;
// Provided by VK_KHR_extended_flags, VK_KHR_maintenance5
static const VkPipelineCreateFlagBits2 VK_PIPELINE_CREATE_2_DERIVATIVE_BIT_KHR = 0x00000004ULL;
// Provided by VK_KHR_extended_flags, VK_KHR_maintenance5
static const VkPipelineCreateFlagBits2 VK_PIPELINE_CREATE_2_VIEW_INDEX_FROM_DEVICE_INDEX_BIT_KHR = 0x00000008ULL;
// Provided by VK_KHR_extended_flags, VK_KHR_maintenance5
static const VkPipelineCreateFlagBits2 VK_PIPELINE_CREATE_2_DISPATCH_BASE_BIT_KHR = 0x00000010ULL;
// Provided by VK_KHR_extended_flags with VK_NV_ray_tracing, VK_KHR_maintenance5 with VK_NV_ray_tracing
static const VkPipelineCreateFlagBits2 VK_PIPELINE_CREATE_2_DEFER_COMPILE_BIT_NV = 0x00000020ULL;
// Provided by VK_KHR_extended_flags with VK_KHR_pipeline_executable_properties, VK_KHR_maintenance5 with VK_KHR_pipeline_executable_properties
static const VkPipelineCreateFlagBits2 VK_PIPELINE_CREATE_2_CAPTURE_STATISTICS_BIT_KHR = 0x00000040ULL;
// Provided by VK_KHR_extended_flags with VK_KHR_pipeline_executable_properties, VK_KHR_maintenance5 with VK_KHR_pipeline_executable_properties
static const VkPipelineCreateFlagBits2 VK_PIPELINE_CREATE_2_CAPTURE_INTERNAL_REPRESENTATIONS_BIT_KHR = 0x00000080ULL;
// Provided by VK_KHR_extended_flags with VK_VERSION_1_3 or VK_EXT_pipeline_creation_cache_control, VK_KHR_maintenance5 with VK_VERSION_1_3 or VK_EXT_pipeline_creation_cache_control
static const VkPipelineCreateFlagBits2 VK_PIPELINE_CREATE_2_FAIL_ON_PIPELINE_COMPILE_REQUIRED_BIT_KHR = 0x00000100ULL;
// Provided by VK_KHR_extended_flags with VK_VERSION_1_3 or VK_EXT_pipeline_creation_cache_control, VK_KHR_maintenance5 with VK_VERSION_1_3 or VK_EXT_pipeline_creation_cache_control
static const VkPipelineCreateFlagBits2 VK_PIPELINE_CREATE_2_EARLY_RETURN_ON_FAILURE_BIT_KHR = 0x00000200ULL;
// Provided by VK_KHR_extended_flags with VK_EXT_graphics_pipeline_library, VK_KHR_maintenance5 with VK_EXT_graphics_pipeline_library
static const VkPipelineCreateFlagBits2 VK_PIPELINE_CREATE_2_LINK_TIME_OPTIMIZATION_BIT_EXT = 0x00000400ULL;
// Provided by VK_KHR_extended_flags with VK_EXT_graphics_pipeline_library, VK_KHR_maintenance5 with VK_EXT_graphics_pipeline_library
static const VkPipelineCreateFlagBits2 VK_PIPELINE_CREATE_2_RETAIN_LINK_TIME_OPTIMIZATION_INFO_BIT_EXT = 0x00800000ULL;
// Provided by VK_KHR_extended_flags with VK_KHR_pipeline_library, VK_KHR_maintenance5 with VK_KHR_pipeline_library
static const VkPipelineCreateFlagBits2 VK_PIPELINE_CREATE_2_LIBRARY_BIT_KHR = 0x00000800ULL;
// Provided by VK_KHR_extended_flags with VK_KHR_ray_tracing_pipeline, VK_KHR_maintenance5 with VK_KHR_ray_tracing_pipeline
static const VkPipelineCreateFlagBits2 VK_PIPELINE_CREATE_2_RAY_TRACING_SKIP_TRIANGLES_BIT_KHR = 0x00001000ULL;
// Provided by VK_KHR_extended_flags with VK_KHR_ray_tracing_pipeline, VK_KHR_maintenance5 with VK_KHR_ray_tracing_pipeline
static const VkPipelineCreateFlagBits2 VK_PIPELINE_CREATE_2_RAY_TRACING_SKIP_AABBS_BIT_KHR = 0x00002000ULL;
// Provided by VK_KHR_extended_flags with VK_KHR_ray_tracing_pipeline, VK_KHR_maintenance5 with VK_KHR_ray_tracing_pipeline
static const VkPipelineCreateFlagBits2 VK_PIPELINE_CREATE_2_RAY_TRACING_NO_NULL_ANY_HIT_SHADERS_BIT_KHR = 0x00004000ULL;
// Provided by VK_KHR_extended_flags with VK_KHR_ray_tracing_pipeline, VK_KHR_maintenance5 with VK_KHR_ray_tracing_pipeline
static const VkPipelineCreateFlagBits2 VK_PIPELINE_CREATE_2_RAY_TRACING_NO_NULL_CLOSEST_HIT_SHADERS_BIT_KHR = 0x00008000ULL;
// Provided by VK_KHR_extended_flags with VK_KHR_ray_tracing_pipeline, VK_KHR_maintenance5 with VK_KHR_ray_tracing_pipeline
static const VkPipelineCreateFlagBits2 VK_PIPELINE_CREATE_2_RAY_TRACING_NO_NULL_MISS_SHADERS_BIT_KHR = 0x00010000ULL;
// Provided by VK_KHR_extended_flags with VK_KHR_ray_tracing_pipeline, VK_KHR_maintenance5 with VK_KHR_ray_tracing_pipeline
static const VkPipelineCreateFlagBits2 VK_PIPELINE_CREATE_2_RAY_TRACING_NO_NULL_INTERSECTION_SHADERS_BIT_KHR = 0x00020000ULL;
// Provided by VK_KHR_extended_flags with VK_KHR_ray_tracing_pipeline, VK_KHR_maintenance5 with VK_KHR_ray_tracing_pipeline
static const VkPipelineCreateFlagBits2 VK_PIPELINE_CREATE_2_RAY_TRACING_SHADER_GROUP_HANDLE_CAPTURE_REPLAY_BIT_KHR = 0x00080000ULL;
// Provided by VK_KHR_extended_flags with VK_NV_device_generated_commands, VK_KHR_maintenance5 with VK_NV_device_generated_commands
static const VkPipelineCreateFlagBits2 VK_PIPELINE_CREATE_2_INDIRECT_BINDABLE_BIT_NV = 0x00040000ULL;
// Provided by VK_KHR_extended_flags with VK_NV_ray_tracing_motion_blur, VK_KHR_maintenance5 with VK_NV_ray_tracing_motion_blur
static const VkPipelineCreateFlagBits2 VK_PIPELINE_CREATE_2_RAY_TRACING_ALLOW_MOTION_BIT_NV = 0x00100000ULL;
// Provided by VK_KHR_extended_flags with (VK_KHR_dynamic_rendering or VK_VERSION_1_3) and VK_KHR_fragment_shading_rate, VK_KHR_maintenance5 with (VK_KHR_dynamic_rendering or VK_VERSION_1_3) and VK_KHR_fragment_shading_rate
static const VkPipelineCreateFlagBits2 VK_PIPELINE_CREATE_2_RENDERING_FRAGMENT_SHADING_RATE_ATTACHMENT_BIT_KHR = 0x00200000ULL;
// Provided by VK_KHR_extended_flags with (VK_KHR_dynamic_rendering or VK_VERSION_1_3) and VK_EXT_fragment_density_map, VK_KHR_maintenance5 with (VK_KHR_dynamic_rendering or VK_VERSION_1_3) and VK_EXT_fragment_density_map
static const VkPipelineCreateFlagBits2 VK_PIPELINE_CREATE_2_RENDERING_FRAGMENT_DENSITY_MAP_ATTACHMENT_BIT_EXT = 0x00400000ULL;
// Provided by VK_KHR_extended_flags with VK_EXT_attachment_feedback_loop_layout, VK_KHR_maintenance5 with VK_EXT_attachment_feedback_loop_layout
static const VkPipelineCreateFlagBits2 VK_PIPELINE_CREATE_2_COLOR_ATTACHMENT_FEEDBACK_LOOP_BIT_EXT = 0x02000000ULL;
// Provided by VK_KHR_extended_flags with VK_EXT_attachment_feedback_loop_layout, VK_KHR_maintenance5 with VK_EXT_attachment_feedback_loop_layout
static const VkPipelineCreateFlagBits2 VK_PIPELINE_CREATE_2_DEPTH_STENCIL_ATTACHMENT_FEEDBACK_LOOP_BIT_EXT = 0x04000000ULL;
// Provided by VK_KHR_maintenance5 with VK_VERSION_1_4 or VK_EXT_pipeline_protected_access
static const VkPipelineCreateFlagBits2 VK_PIPELINE_CREATE_2_NO_PROTECTED_ACCESS_BIT_EXT = 0x08000000ULL;
// Provided by VK_KHR_maintenance5 with VK_VERSION_1_4 or VK_EXT_pipeline_protected_access
static const VkPipelineCreateFlagBits2 VK_PIPELINE_CREATE_2_PROTECTED_ACCESS_ONLY_BIT_EXT = 0x40000000ULL;
// Provided by VK_KHR_extended_flags with VK_NV_displacement_micromap, VK_KHR_maintenance5 with VK_NV_displacement_micromap
#ifdef VK_ENABLE_BETA_EXTENSIONS
static const VkPipelineCreateFlagBits2 VK_PIPELINE_CREATE_2_RAY_TRACING_DISPLACEMENT_MICROMAP_BIT_NV = 0x10000000ULL;
#endif
// Provided by VK_KHR_extended_flags with VK_EXT_descriptor_buffer, VK_KHR_maintenance5 with VK_EXT_descriptor_buffer
static const VkPipelineCreateFlagBits2 VK_PIPELINE_CREATE_2_DESCRIPTOR_BUFFER_BIT_EXT = 0x20000000ULL;
// Provided by VK_KHR_extended_flags with VK_ARM_pipeline_opacity_micromap, VK_KHR_maintenance5 with VK_ARM_pipeline_opacity_micromap, VK_ARM_pipeline_opacity_micromap
static const VkPipelineCreateFlagBits2 VK_PIPELINE_CREATE_2_DISALLOW_OPACITY_MICROMAP_BIT_ARM = 0x2000000000ULL;
// Provided by VK_KHR_maintenance5 with VK_ARM_shader_instrumentation, VK_ARM_shader_instrumentation
static const VkPipelineCreateFlagBits2 VK_PIPELINE_CREATE_2_INSTRUMENT_SHADERS_BIT_ARM = 0x8000000000ULL;
// Provided by VK_KHR_pipeline_binary
static const VkPipelineCreateFlagBits2 VK_PIPELINE_CREATE_2_CAPTURE_DATA_BIT_KHR = 0x80000000ULL;
// Provided by VK_EXT_device_generated_commands
static const VkPipelineCreateFlagBits2 VK_PIPELINE_CREATE_2_INDIRECT_BINDABLE_BIT_EXT = 0x4000000000ULL;
// Provided by VK_VALVE_fragment_density_map_layered
static const VkPipelineCreateFlagBits2 VK_PIPELINE_CREATE_2_PER_LAYER_FRAGMENT_DENSITY_BIT_VALVE = 0x10000000000ULL;
// Provided by VK_KHR_opacity_micromap with VK_VERSION_1_4 or VK_KHR_extended_flags or VK_KHR_maintenance5
static const VkPipelineCreateFlagBits2 VK_PIPELINE_CREATE_2_RAY_TRACING_OPACITY_MICROMAP_BIT_KHR = 0x01000000ULL;
// Provided by VK_KHR_opacity_micromap with VK_VERSION_1_4 or VK_KHR_extended_flags or VK_KHR_maintenance5
static const VkPipelineCreateFlagBits2 VK_PIPELINE_CREATE_2_OPACITY_MICROMAP_DISALLOW_MIXED_SPECIAL_INDEX_BIT_KHR = 0x20000000000ULL;
// Provided by VK_EXT_shader_64bit_indexing
static const VkPipelineCreateFlagBits2 VK_PIPELINE_CREATE_2_64_BIT_INDEXING_BIT_EXT = 0x80000000000ULL;
// Provided by VK_AMDX_multi_level_acceleration_structure
#ifdef VK_ENABLE_BETA_EXTENSIONS
static const VkPipelineCreateFlagBits2 VK_PIPELINE_CREATE_2_RAY_TRACING_ALLOW_MULTI_LEVEL_ACCELERATION_STRUCTURES_BIT_AMDX = 0x800000000000ULL;
#endif
```

```c
// Provided by VK_KHR_extended_flags, VK_KHR_maintenance5
// Equivalent to VkPipelineCreateFlagBits2
typedef VkPipelineCreateFlagBits2 VkPipelineCreateFlagBits2KHR;
```

## Description

- [VK\_PIPELINE\_CREATE\_2\_DISABLE\_OPTIMIZATION\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCreateFlagBits2KHR.html) specifies that the created pipeline will not be optimized. Using this flag **may** reduce the time taken to create the pipeline.
- [VK\_PIPELINE\_CREATE\_2\_ALLOW\_DERIVATIVES\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCreateFlagBits2KHR.html) specifies that the pipeline to be created is allowed to be the parent of a pipeline that will be created in a subsequent pipeline creation call.
- [VK\_PIPELINE\_CREATE\_2\_DERIVATIVE\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCreateFlagBits2KHR.html) specifies that the pipeline to be created will be a child of a previously created parent pipeline.
- [VK\_PIPELINE\_CREATE\_2\_VIEW\_INDEX\_FROM\_DEVICE\_INDEX\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCreateFlagBits2KHR.html) specifies that any shader input variables decorated as `ViewIndex` will be assigned values as if they were decorated as `DeviceIndex`.
- [VK\_PIPELINE\_CREATE\_2\_DISPATCH\_BASE\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCreateFlagBits2KHR.html) specifies that a compute pipeline **can** be used with [vkCmdDispatchBase](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdDispatchBase.html) with a non-zero base workgroup.
- [VK\_PIPELINE\_CREATE\_2\_DEFER\_COMPILE\_BIT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCreateFlagBits2KHR.html) specifies that a pipeline is created with all shaders in the deferred state. Before using the pipeline the application **must** call [vkCompileDeferredNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkCompileDeferredNV.html) exactly once on each shader in the pipeline before using the pipeline.
- [VK\_PIPELINE\_CREATE\_2\_CAPTURE\_STATISTICS\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCreateFlagBits2KHR.html) specifies that the shader compiler should capture statistics for the pipeline executables produced by the compile process which **can** later be retrieved by calling [vkGetPipelineExecutableStatisticsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPipelineExecutableStatisticsKHR.html). Enabling this flag **must** not affect the final compiled pipeline but **may** disable pipeline caching or otherwise affect pipeline creation time.
- [VK\_PIPELINE\_CREATE\_2\_CAPTURE\_INTERNAL\_REPRESENTATIONS\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCreateFlagBits2KHR.html) specifies that the shader compiler should capture the internal representations of pipeline executables produced by the compile process which **can** later be retrieved by calling [vkGetPipelineExecutableInternalRepresentationsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPipelineExecutableInternalRepresentationsKHR.html). Enabling this flag **must** not affect the final compiled pipeline but **may** disable pipeline caching or otherwise affect pipeline creation time. When capturing IR from pipelines created with pipeline libraries, there is no guarantee that IR from libraries **can** be retrieved from the linked pipeline. Applications **should** retrieve IR from each library, and any linked pipelines, separately.
- [VK\_PIPELINE\_CREATE\_2\_LIBRARY\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCreateFlagBits2KHR.html) specifies that the pipeline **cannot** be used directly, and instead defines a *pipeline library* that **can** be combined with other pipelines using the [VkPipelineLibraryCreateInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineLibraryCreateInfoKHR.html) structure. This is available in ray tracing and graphics pipelines.
- [VK\_PIPELINE\_CREATE\_2\_RAY\_TRACING\_NO\_NULL\_ANY\_HIT\_SHADERS\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCreateFlagBits2KHR.html) specifies that an any-hit shader will always be present when an any-hit shader would be executed. A NULL any-hit shader is an any-hit shader which is effectively [VK\_SHADER\_UNUSED\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VK_SHADER_UNUSED_KHR.html), such as from a shader group consisting entirely of zeros.
- [VK\_PIPELINE\_CREATE\_2\_RAY\_TRACING\_NO\_NULL\_CLOSEST\_HIT\_SHADERS\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCreateFlagBits2KHR.html) specifies that a closest hit shader will always be present when a closest hit shader would be executed. A NULL closest hit shader is a closest hit shader which is effectively [VK\_SHADER\_UNUSED\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VK_SHADER_UNUSED_KHR.html), such as from a shader group consisting entirely of zeros.
- [VK\_PIPELINE\_CREATE\_2\_RAY\_TRACING\_NO\_NULL\_MISS\_SHADERS\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCreateFlagBits2KHR.html) specifies that a miss shader will always be present when a miss shader would be executed. A NULL miss shader is a miss shader which is effectively [VK\_SHADER\_UNUSED\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VK_SHADER_UNUSED_KHR.html), such as from a shader group consisting entirely of zeros.
- [VK\_PIPELINE\_CREATE\_2\_RAY\_TRACING\_NO\_NULL\_INTERSECTION\_SHADERS\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCreateFlagBits2KHR.html) specifies that an intersection shader will always be present when an intersection shader would be executed. A NULL intersection shader is an intersection shader which is effectively [VK\_SHADER\_UNUSED\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VK_SHADER_UNUSED_KHR.html), such as from a shader group consisting entirely of zeros.
- [VK\_PIPELINE\_CREATE\_2\_RAY\_TRACING\_SKIP\_TRIANGLES\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCreateFlagBits2KHR.html) specifies that all built-in primitives including triangles, spheres, and LSS primitives will be skipped during traversal using [pipeline trace ray](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#glossary-pipeline-trace-ray) instructions.
- [VK\_PIPELINE\_CREATE\_2\_RAY\_TRACING\_SKIP\_BUILT\_IN\_PRIMITIVES\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCreateFlagBits2KHR.html) is an alias for [VK\_PIPELINE\_CREATE\_2\_RAY\_TRACING\_SKIP\_TRIANGLES\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCreateFlagBits2KHR.html).
- [VK\_PIPELINE\_CREATE\_2\_RAY\_TRACING\_SKIP\_AABBS\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCreateFlagBits2KHR.html) specifies that AABB primitives will be skipped during traversal using [pipeline trace ray](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#glossary-pipeline-trace-ray) instructions.
- [VK\_PIPELINE\_CREATE\_2\_RAY\_TRACING\_SHADER\_GROUP\_HANDLE\_CAPTURE\_REPLAY\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCreateFlagBits2KHR.html) specifies that the shader group handles **can** be saved and reused on a subsequent run (e.g. for trace capture and replay).
- [VK\_PIPELINE\_CREATE\_2\_RAY\_TRACING\_ALLOW\_SPHERES\_AND\_LINEAR\_SWEPT\_SPHERES\_BIT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCreateFlagBits2KHR.html) specifies that the pipeline is allowed to use spheres or linear swept spheres as a geometry type in the acceleration structures. Using this flag **may** affect performance.
- [VK\_PIPELINE\_CREATE\_2\_INDIRECT\_BINDABLE\_BIT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCreateFlagBits2KHR.html) specifies that the pipeline can be used in combination with [https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#device-generated-commands](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#device-generated-commands).
- [VK\_PIPELINE\_CREATE\_2\_INDIRECT\_BINDABLE\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCreateFlagBits2KHR.html) specifies that the pipeline **can** be used in a `VkIndirectExecutionSetEXT`.
- [VK\_PIPELINE\_CREATE\_2\_FAIL\_ON\_PIPELINE\_COMPILE\_REQUIRED\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCreateFlagBits2KHR.html) specifies that pipeline creation will fail if a compile is required for creation of a valid [VkPipeline](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipeline.html) object; [VK\_PIPELINE\_COMPILE\_REQUIRED](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) will be returned by pipeline creation, and the [VkPipeline](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipeline.html) will be [VK\_NULL\_HANDLE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_NULL_HANDLE.html).
- When creating multiple pipelines, [VK\_PIPELINE\_CREATE\_2\_EARLY\_RETURN\_ON\_FAILURE\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCreateFlagBits2KHR.html) specifies that control will be returned to the application if any individual pipeline returns a result which is not [VK\_SUCCESS](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) rather than continuing to create additional pipelines.
- [VK\_PIPELINE\_CREATE\_2\_RAY\_TRACING\_ALLOW\_MOTION\_BIT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCreateFlagBits2KHR.html) specifies that the pipeline is allowed to use `OpTraceRayMotionNV`.
- [VK\_PIPELINE\_CREATE\_2\_RENDERING\_FRAGMENT\_SHADING\_RATE\_ATTACHMENT\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCreateFlagBits2KHR.html) specifies that the pipeline will be used with a fragment shading rate attachment.
- [VK\_PIPELINE\_CREATE\_2\_RENDERING\_FRAGMENT\_DENSITY\_MAP\_ATTACHMENT\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCreateFlagBits2KHR.html) specifies that the pipeline will be used with a fragment density map attachment.
- [VK\_PIPELINE\_CREATE\_2\_PER\_LAYER\_FRAGMENT\_DENSITY\_BIT\_VALVE](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCreateFlagBits2KHR.html) specifies that the pipeline **can** be used with layered fragment density maps.
- [VK\_PIPELINE\_CREATE\_2\_LINK\_TIME\_OPTIMIZATION\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCreateFlagBits2KHR.html) specifies that pipeline libraries being linked into this library **should** have link time optimizations applied. If this bit is omitted, implementations **should** instead perform linking as rapidly as possible.
- [VK\_PIPELINE\_CREATE\_2\_RETAIN\_LINK\_TIME\_OPTIMIZATION\_INFO\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCreateFlagBits2KHR.html) specifies that pipeline libraries should retain any information necessary to later perform an optimal link with [VK\_PIPELINE\_CREATE\_2\_LINK\_TIME\_OPTIMIZATION\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCreateFlagBits2KHR.html).
- [VK\_PIPELINE\_CREATE\_2\_DESCRIPTOR\_BUFFER\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCreateFlagBits2KHR.html) specifies that a pipeline will be used with [descriptor buffers](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#descriptorbuffers), rather than [descriptor sets](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#descriptors).
- [VK\_PIPELINE\_CREATE\_2\_COLOR\_ATTACHMENT\_FEEDBACK\_LOOP\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCreateFlagBits2KHR.html) specifies that the pipeline **may** be used with an attachment [feedback loop](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#renderpass-feedbackloop) including color attachments.
- [VK\_PIPELINE\_CREATE\_2\_DEPTH\_STENCIL\_ATTACHMENT\_FEEDBACK\_LOOP\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCreateFlagBits2KHR.html) specifies that the pipeline **may** be used with an attachment [feedback loop](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#renderpass-feedbackloop) including depth-stencil attachments.
- [VK\_PIPELINE\_CREATE\_2\_RAY\_TRACING\_OPACITY\_MICROMAP\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCreateFlagBits2KHR.html) specifies that the ray tracing pipeline **can** be used with acceleration structures which reference an opacity micromap array. This flag has no effect on using opacity micromaps with ray queries.
- [VK\_PIPELINE\_CREATE\_2\_RAY\_TRACING\_DISPLACEMENT\_MICROMAP\_BIT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCreateFlagBits2KHR.html) specifies that the ray tracing pipeline **can** be used with acceleration structures which reference a displacement micromap array.
- [VK\_PIPELINE\_CREATE\_2\_NO\_PROTECTED\_ACCESS\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCreateFlagBits2KHR.html) specifies that the pipeline **must** not be bound to a protected command buffer.
- [VK\_PIPELINE\_CREATE\_2\_PROTECTED\_ACCESS\_ONLY\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCreateFlagBits2KHR.html) specifies that the pipeline **must** not be bound to an unprotected command buffer.
- [VK\_PIPELINE\_CREATE\_2\_CAPTURE\_DATA\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCreateFlagBits2KHR.html) specifies that `VkPipelineBinaryKHR` objects **can** be created from the pipeline. If [VK\_PIPELINE\_CREATE\_2\_CAPTURE\_DATA\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCreateFlagBits2KHR.html) is used, implementations **should** not store pipeline data to an internal cache, if such a cache exists as stated by [`pipelineBinaryInternalCache`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#limits-pipelineBinaryInternalCache). If [`pipelineBinaryPrefersInternalCache`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#limits-pipelineBinaryPrefersInternalCache) is [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html), applications **should** not use [VK\_PIPELINE\_CREATE\_2\_CAPTURE\_DATA\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCreateFlagBits2KHR.html).
- [VK\_PIPELINE\_CREATE\_2\_ENABLE\_LEGACY\_DITHERING\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCreateFlagBits2KHR.html) specifies that the pipeline will be used in a render pass that is begun with [VK\_RENDERING\_ENABLE\_LEGACY\_DITHERING\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderingFlagBitsKHR.html).
- [VK\_PIPELINE\_CREATE\_2\_EXECUTION\_GRAPH\_BIT\_AMDX](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCreateFlagBits2KHR.html) specifies that the pipeline will be used in an [execution graph](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#executiongraphs).
- [VK\_PIPELINE\_CREATE\_2\_DISALLOW\_OPACITY\_MICROMAP\_BIT\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCreateFlagBits2KHR.html) specifies that the pipeline **must** not be used with acceleration structures which reference an opacity micromap.
- [VK\_PIPELINE\_CREATE\_2\_OPACITY\_MICROMAP\_DISALLOW\_MIXED\_SPECIAL\_INDEX\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCreateFlagBits2KHR.html) specifies that the pipeline **cannot** be used with acceleration structures which are built with geometry that have an index buffer including both special indices and indices pointing to an associated micromap array. Geometry which has an index buffer using only special indices without an associated micromap array **can** be used with this flag.
- [VK\_PIPELINE\_CREATE\_2\_64\_BIT\_INDEXING\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCreateFlagBits2KHR.html) specifies that the pipeline enables [64-bit indexing](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#spirvenv-64bindexing).
- [VK\_PIPELINE\_CREATE\_2\_DESCRIPTOR\_HEAP\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCreateFlagBits2KHR.html) specifies that the pipeline will use descriptor heap mappings instead of descriptor set layouts.
- [VK\_PIPELINE\_CREATE\_2\_RAY\_TRACING\_ALLOW\_MULTI\_LEVEL\_ACCELERATION\_STRUCTURES\_BIT\_AMDX](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCreateFlagBits2KHR.html) specifies that the pipeline supports mid-level acceleration structures within an acceleration structure hierarchy during traversal.
- [VK\_PIPELINE\_CREATE\_2\_INSTRUMENT\_SHADERS\_BIT\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCreateFlagBits2KHR.html) specifies that the shaders in the pipeline will be instrumented.

It is valid to set both [VK\_PIPELINE\_CREATE\_2\_ALLOW\_DERIVATIVES\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCreateFlagBits2KHR.html) and [VK\_PIPELINE\_CREATE\_2\_DERIVATIVE\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCreateFlagBits2KHR.html). This allows a pipeline to be both a parent and possibly a child in a pipeline hierarchy. See [Pipeline Derivatives](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#pipelines-pipeline-derivatives) for more information.

When an implementation is looking up a pipeline in a [pipeline cache](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#pipelines-cache), if that pipeline is being created using linked libraries, implementations **should** always return an equivalent pipeline created with [VK\_PIPELINE\_CREATE\_2\_LINK\_TIME\_OPTIMIZATION\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCreateFlagBits2KHR.html) if available, whether or not that bit was specified.

> Using [VK\_PIPELINE\_CREATE\_2\_LINK\_TIME\_OPTIMIZATION\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCreateFlagBits2KHR.html) (or not) when linking pipeline libraries is intended as a performance tradeoff between host and device. If the bit is omitted, linking should be faster and produce a pipeline more rapidly, but performance of the pipeline on the target device may be reduced. If the bit is included, linking may be slower but should produce a pipeline with device performance comparable to a monolithically created pipeline. Using both options can allow latency-sensitive applications to generate a suboptimal but usable pipeline quickly, and then perform an optimal link in the background, substituting the result for the suboptimally linked pipeline as soon as it is available.

## See Also

[VK\_KHR\_extended\_flags](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_extended_flags.html), [VK\_KHR\_maintenance5](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_maintenance5.html), [VK\_VERSION\_1\_4](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_4.html), [VkPipelineCreateFlags2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCreateFlags2.html)
