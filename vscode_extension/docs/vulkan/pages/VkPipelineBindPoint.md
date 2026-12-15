[**VkPipelineBindPoint**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineBindPoint.html) — Specify the bind point of a pipeline object to a command buffer

Possible values of [vkCmdBindPipeline](https://docs.vulkan.org/refpages/latest/refpages/source/vkCmdBindPipeline.html)::`pipelineBindPoint`, specifying the bind point of a pipeline object, are:

```c
// Provided by VK_VERSION_1_0
typedef enum VkPipelineBindPoint {
    VK_PIPELINE_BIND_POINT_GRAPHICS = 0,
    VK_PIPELINE_BIND_POINT_COMPUTE = 1,
#ifdef VK_ENABLE_BETA_EXTENSIONS
  // Provided by VK_AMDX_shader_enqueue
    VK_PIPELINE_BIND_POINT_EXECUTION_GRAPH_AMDX = 1000134000,
#endif
  // Provided by VK_KHR_ray_tracing_pipeline
    VK_PIPELINE_BIND_POINT_RAY_TRACING_KHR = 1000165000,
  // Provided by VK_HUAWEI_subpass_shading
    VK_PIPELINE_BIND_POINT_SUBPASS_SHADING_HUAWEI = 1000369003,
  // Provided by VK_ARM_data_graph
    VK_PIPELINE_BIND_POINT_DATA_GRAPH_ARM = 1000507000,
  // Provided by VK_NV_ray_tracing
    VK_PIPELINE_BIND_POINT_RAY_TRACING_NV = VK_PIPELINE_BIND_POINT_RAY_TRACING_KHR,
} VkPipelineBindPoint;
```

## Description

- [VK\_PIPELINE\_BIND\_POINT\_COMPUTE](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineBindPoint.html) specifies binding as a compute pipeline.
- [VK\_PIPELINE\_BIND\_POINT\_GRAPHICS](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineBindPoint.html) specifies binding as a graphics pipeline.
- [VK\_PIPELINE\_BIND\_POINT\_RAY\_TRACING\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineBindPoint.html) specifies binding as a ray tracing pipeline.
- [VK\_PIPELINE\_BIND\_POINT\_SUBPASS\_SHADING\_HUAWEI](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineBindPoint.html) specifies binding as a subpass shading pipeline.
- [VK\_PIPELINE\_BIND\_POINT\_EXECUTION\_GRAPH\_AMDX](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineBindPoint.html) specifies binding as an [execution graph pipeline](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#executiongraphs).
