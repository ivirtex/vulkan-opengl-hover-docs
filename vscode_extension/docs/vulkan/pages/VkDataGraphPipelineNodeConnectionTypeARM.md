[**VkDataGraphPipelineNodeConnectionTypeARM**](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelineNodeConnectionTypeARM.html) — Connection points for a fixed-function data graph node

Possible values of [VkDataGraphPipelineNodeConnectionTypeARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelineNodeConnectionTypeARM.html), specifying the connection points of a data graph pipeline node, are:

```c
// Provided by VK_ARM_data_graph_optical_flow
typedef enum VkDataGraphPipelineNodeConnectionTypeARM {
  // Provided by VK_ARM_data_graph_optical_flow
    VK_DATA_GRAPH_PIPELINE_NODE_CONNECTION_TYPE_OPTICAL_FLOW_INPUT_ARM = 1000631000,
  // Provided by VK_ARM_data_graph_optical_flow
    VK_DATA_GRAPH_PIPELINE_NODE_CONNECTION_TYPE_OPTICAL_FLOW_REFERENCE_ARM = 1000631001,
  // Provided by VK_ARM_data_graph_optical_flow
    VK_DATA_GRAPH_PIPELINE_NODE_CONNECTION_TYPE_OPTICAL_FLOW_HINT_ARM = 1000631002,
  // Provided by VK_ARM_data_graph_optical_flow
    VK_DATA_GRAPH_PIPELINE_NODE_CONNECTION_TYPE_OPTICAL_FLOW_FLOW_VECTOR_ARM = 1000631003,
  // Provided by VK_ARM_data_graph_optical_flow
    VK_DATA_GRAPH_PIPELINE_NODE_CONNECTION_TYPE_OPTICAL_FLOW_COST_ARM = 1000631004,
} VkDataGraphPipelineNodeConnectionTypeARM;
```

## Description

- [VK\_DATA\_GRAPH\_PIPELINE\_NODE\_CONNECTION\_TYPE\_OPTICAL\_FLOW\_INPUT\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelineNodeConnectionTypeARM.html) specifies the connection point for the input image of an optical flow node.
- [VK\_DATA\_GRAPH\_PIPELINE\_NODE\_CONNECTION\_TYPE\_OPTICAL\_FLOW\_REFERENCE\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelineNodeConnectionTypeARM.html) specifies the connection point for the input reference image of an optical flow node.
- [VK\_DATA\_GRAPH\_PIPELINE\_NODE\_CONNECTION\_TYPE\_OPTICAL\_FLOW\_HINT\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelineNodeConnectionTypeARM.html) specifies the connection point for the optional external hint flow vector map of an optical flow node.
- [VK\_DATA\_GRAPH\_PIPELINE\_NODE\_CONNECTION\_TYPE\_OPTICAL\_FLOW\_FLOW\_VECTOR\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelineNodeConnectionTypeARM.html) specifies the connection point for the output flow vector map of an optical flow node.
- [VK\_DATA\_GRAPH\_PIPELINE\_NODE\_CONNECTION\_TYPE\_OPTICAL\_FLOW\_COST\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelineNodeConnectionTypeARM.html) specifies the connection point for the optional output cost map of an optical flow node.

## See Also

[VK\_ARM\_data\_graph\_optical\_flow](https://docs.vulkan.org/refpages/latest/refpages/source/VK_ARM_data_graph_optical_flow.html), [VkDataGraphPipelineSingleNodeConnectionARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelineSingleNodeConnectionARM.html)
