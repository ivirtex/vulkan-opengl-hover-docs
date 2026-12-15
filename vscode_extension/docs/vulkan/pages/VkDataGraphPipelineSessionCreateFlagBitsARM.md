[**VkDataGraphPipelineSessionCreateFlagBitsARM**](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelineSessionCreateFlagBitsARM.html) — Bitmask specifying additional parameters of a data graph pipeline session

Bits which **can** be set in [VkDataGraphPipelineSessionCreateInfoARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelineSessionCreateInfoARM.html)::`flags`, specifying additional parameters of a data graph pipeline session, are:

```c
// Provided by VK_ARM_data_graph
// Flag bits for VkDataGraphPipelineSessionCreateFlagBitsARM
typedef VkFlags64 VkDataGraphPipelineSessionCreateFlagBitsARM;
static const VkDataGraphPipelineSessionCreateFlagBitsARM VK_DATA_GRAPH_PIPELINE_SESSION_CREATE_PROTECTED_BIT_ARM = 0x00000001ULL;
// Provided by VK_ARM_data_graph_optical_flow
static const VkDataGraphPipelineSessionCreateFlagBitsARM VK_DATA_GRAPH_PIPELINE_SESSION_CREATE_OPTICAL_FLOW_CACHE_BIT_ARM = 0x00000002ULL;
```

## Description

- [VK\_DATA\_GRAPH\_PIPELINE\_SESSION\_CREATE\_PROTECTED\_BIT\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelineSessionCreateFlagBitsARM.html) specifies that the data graph pipeline session is backed by protected memory.
- [VK\_DATA\_GRAPH\_PIPELINE\_SESSION\_CREATE\_OPTICAL\_FLOW\_CACHE\_BIT\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelineSessionCreateFlagBitsARM.html) specifies that the data graph pipeline session has a cache for optical flow operations. Enabling the cache is required for the implementation to use temporal hints.

## See Also

[VK\_ARM\_data\_graph](https://docs.vulkan.org/refpages/latest/refpages/source/VK_ARM_data_graph.html), [VkDataGraphPipelineSessionCreateFlagsARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelineSessionCreateFlagsARM.html)
