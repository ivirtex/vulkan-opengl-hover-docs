[**VkQueryType**](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryType.html) — Specify the type of queries managed by a query pool

Possible values of [VkQueryPoolCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryPoolCreateInfo.html)::`queryType`, specifying the type of queries managed by the pool, are:

```c
// Provided by VK_VERSION_1_0
typedef enum VkQueryType {
    VK_QUERY_TYPE_OCCLUSION = 0,
    VK_QUERY_TYPE_PIPELINE_STATISTICS = 1,
    VK_QUERY_TYPE_TIMESTAMP = 2,
  // Provided by VK_KHR_video_queue
    VK_QUERY_TYPE_RESULT_STATUS_ONLY_KHR = 1000023000,
  // Provided by VK_EXT_transform_feedback
    VK_QUERY_TYPE_TRANSFORM_FEEDBACK_STREAM_EXT = 1000028004,
  // Provided by VK_KHR_performance_query
    VK_QUERY_TYPE_PERFORMANCE_QUERY_KHR = 1000116000,
  // Provided by VK_KHR_acceleration_structure
    VK_QUERY_TYPE_ACCELERATION_STRUCTURE_COMPACTED_SIZE_KHR = 1000150000,
  // Provided by VK_KHR_acceleration_structure
    VK_QUERY_TYPE_ACCELERATION_STRUCTURE_SERIALIZATION_SIZE_KHR = 1000150001,
  // Provided by VK_NV_ray_tracing
    VK_QUERY_TYPE_ACCELERATION_STRUCTURE_COMPACTED_SIZE_NV = 1000165000,
  // Provided by VK_QCOM_elapsed_timer_query
    VK_QUERY_TYPE_TIME_ELAPSED_QCOM = 1000173000,
  // Provided by VK_INTEL_performance_query
    VK_QUERY_TYPE_PERFORMANCE_QUERY_INTEL = 1000210000,
  // Provided by VK_KHR_video_encode_queue
    VK_QUERY_TYPE_VIDEO_ENCODE_FEEDBACK_KHR = 1000299000,
  // Provided by VK_EXT_mesh_shader
    VK_QUERY_TYPE_MESH_PRIMITIVES_GENERATED_EXT = 1000328000,
  // Provided by VK_EXT_primitives_generated_query
    VK_QUERY_TYPE_PRIMITIVES_GENERATED_EXT = 1000382000,
  // Provided by VK_KHR_ray_tracing_maintenance1
    VK_QUERY_TYPE_ACCELERATION_STRUCTURE_SERIALIZATION_BOTTOM_LEVEL_POINTERS_KHR = 1000386000,
  // Provided by VK_KHR_ray_tracing_maintenance1
    VK_QUERY_TYPE_ACCELERATION_STRUCTURE_SIZE_KHR = 1000386001,
  // Provided by VK_EXT_opacity_micromap
    VK_QUERY_TYPE_MICROMAP_SERIALIZATION_SIZE_EXT = 1000396000,
  // Provided by VK_EXT_opacity_micromap
    VK_QUERY_TYPE_MICROMAP_COMPACTED_SIZE_EXT = 1000396001,
} VkQueryType;
```

## Description

- [VK\_QUERY\_TYPE\_OCCLUSION](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryType.html) specifies an [occlusion query](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#queries-occlusion).
- [VK\_QUERY\_TYPE\_PIPELINE\_STATISTICS](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryType.html) specifies a [pipeline statistics query](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#queries-pipestats).
- [VK\_QUERY\_TYPE\_TIMESTAMP](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryType.html) specifies a [timestamp query](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#queries-timestamps).
- [VK\_QUERY\_TYPE\_PERFORMANCE\_QUERY\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryType.html) specifies a [performance query](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#queries-performance).
- [VK\_QUERY\_TYPE\_TRANSFORM\_FEEDBACK\_STREAM\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryType.html) specifies a [transform feedback query](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#queries-transform-feedback).
- [VK\_QUERY\_TYPE\_PRIMITIVES\_GENERATED\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryType.html) specifies a [primitives generated query](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#queries-primitives-generated).
- [VK\_QUERY\_TYPE\_ACCELERATION\_STRUCTURE\_COMPACTED\_SIZE\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryType.html) specifies an [acceleration structure size query](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#acceleration-structure-copying) for use with [vkCmdWriteAccelerationStructuresPropertiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdWriteAccelerationStructuresPropertiesKHR.html) or [vkWriteAccelerationStructuresPropertiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkWriteAccelerationStructuresPropertiesKHR.html).
- [VK\_QUERY\_TYPE\_ACCELERATION\_STRUCTURE\_SERIALIZATION\_SIZE\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryType.html) specifies a [serialization acceleration structure size query](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#acceleration-structure-copying).
- [VK\_QUERY\_TYPE\_ACCELERATION\_STRUCTURE\_SIZE\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryType.html) specifies an [acceleration structure size query](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#acceleration-structure-copying) for use with [vkCmdWriteAccelerationStructuresPropertiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdWriteAccelerationStructuresPropertiesKHR.html) or [vkWriteAccelerationStructuresPropertiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkWriteAccelerationStructuresPropertiesKHR.html).
- [VK\_QUERY\_TYPE\_ACCELERATION\_STRUCTURE\_SERIALIZATION\_BOTTOM\_LEVEL\_POINTERS\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryType.html) specifies a [serialization acceleration structure pointer count query](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#serialized-as-header).
- [VK\_QUERY\_TYPE\_ACCELERATION\_STRUCTURE\_COMPACTED\_SIZE\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryType.html) specifies an [acceleration structure size query](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#acceleration-structure-copying) for use with [vkCmdWriteAccelerationStructuresPropertiesNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdWriteAccelerationStructuresPropertiesNV.html).
- [VK\_QUERY\_TYPE\_PERFORMANCE\_QUERY\_INTEL](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryType.html) specifies a [Intel performance query](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#queries-performance-intel).
- [VK\_QUERY\_TYPE\_RESULT\_STATUS\_ONLY\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryType.html) specifies a [result status query](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#queries-result-status-only).
- [VK\_QUERY\_TYPE\_VIDEO\_ENCODE\_FEEDBACK\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryType.html) specifies a [video encode feedback query](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#queries-video-encode-feedback).
- [VK\_QUERY\_TYPE\_MESH\_PRIMITIVES\_GENERATED\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryType.html) specifies a [generated mesh primitives query](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#queries-mesh-shader).
- [VK\_QUERY\_TYPE\_TIME\_ELAPSED\_QCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryType.html) specifies an [elapsed timer query](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#queries-elapsed-timer).
- [VK\_QUERY\_TYPE\_MICROMAP\_SERIALIZATION\_SIZE\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryType.html) specifies a micromap query to get the size required by a serialized micromap.
- [VK\_QUERY\_TYPE\_MICROMAP\_COMPACTED\_SIZE\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryType.html) specifies a micromap query to get the size required by a compacted micromap.

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VkQueryPoolCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryPoolCreateInfo.html), [vkCmdWriteAccelerationStructuresPropertiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdWriteAccelerationStructuresPropertiesKHR.html), [vkCmdWriteAccelerationStructuresPropertiesNV](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdWriteAccelerationStructuresPropertiesNV.html), [vkCmdWriteMicromapsPropertiesEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdWriteMicromapsPropertiesEXT.html), [vkWriteAccelerationStructuresPropertiesKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkWriteAccelerationStructuresPropertiesKHR.html), [vkWriteMicromapsPropertiesEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkWriteMicromapsPropertiesEXT.html)
