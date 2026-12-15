[**VkDataGraphPipelineSingleNodeCreateInfoARM**](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelineSingleNodeCreateInfoARM.html) — Structure specifying parameters of a newly-created single fixed-function node graph pipeline

The `VkDataGraphPipelineSingleNodeCreateInfoARM` structure is defined as:

```c
// Provided by VK_ARM_data_graph_optical_flow
typedef struct VkDataGraphPipelineSingleNodeCreateInfoARM {
    VkStructureType sType;
    void* pNext;
    VkDataGraphPipelineNodeTypeARM nodeType;
    uint32_t connectionCount;
    const VkDataGraphPipelineSingleNodeConnectionARM* pConnections;
} VkDataGraphPipelineSingleNodeCreateInfoARM;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `nodeType` is a [VkDataGraphPipelineNodeTypeARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelineNodeTypeARM.html) describing the type of this node.
- `connectionCount` is the length of the `pConnections` array.
- `pConnections` is a pointer to an array of `connectionCount` [VkDataGraphPipelineSingleNodeConnectionARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelineSingleNodeConnectionARM.html) structures.

### Valid Usage

- If `nodeType` is [VK\_DATA\_GRAPH\_PIPELINE\_NODE\_TYPE\_OPTICAL\_FLOW\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelineNodeTypeARM.html), then a [VkDataGraphPipelineOpticalFlowCreateInfoARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelineOpticalFlowCreateInfoARM.html) structure **must** be included in the `pNext` chain of this structure
- If `nodeType` is [VK\_DATA\_GRAPH\_PIPELINE\_NODE\_TYPE\_OPTICAL\_FLOW\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelineNodeTypeARM.html), then one and only one [VkDataGraphPipelineSingleNodeConnectionARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelineSingleNodeConnectionARM.html) structure **must** be present in the `pConnections` array for each of the following values of its `connection` member:

  - [VK\_DATA\_GRAPH\_PIPELINE\_NODE\_CONNECTION\_TYPE\_OPTICAL\_FLOW\_INPUT\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelineNodeConnectionTypeARM.html)
  - [VK\_DATA\_GRAPH\_PIPELINE\_NODE\_CONNECTION\_TYPE\_OPTICAL\_FLOW\_REFERENCE\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelineNodeConnectionTypeARM.html)
  - [VK\_DATA\_GRAPH\_PIPELINE\_NODE\_CONNECTION\_TYPE\_OPTICAL\_FLOW\_FLOW\_VECTOR\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelineNodeConnectionTypeARM.html)
- If `nodeType` is [VK\_DATA\_GRAPH\_PIPELINE\_NODE\_TYPE\_OPTICAL\_FLOW\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelineNodeTypeARM.html) and [VkDataGraphPipelineOpticalFlowCreateInfoARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelineOpticalFlowCreateInfoARM.html)::`hintGridSize` is not 0, then one and only one [VkDataGraphPipelineSingleNodeConnectionARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelineSingleNodeConnectionARM.html) structure whose `connection` member is [VK\_DATA\_GRAPH\_PIPELINE\_NODE\_CONNECTION\_TYPE\_OPTICAL\_FLOW\_HINT\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelineNodeConnectionTypeARM.html) **must** be present in the `pConnections` array

## See Also

[VK\_ARM\_data\_graph\_optical\_flow](https://docs.vulkan.org/refpages/latest/refpages/source/VK_ARM_data_graph_optical_flow.html), [VkDataGraphPipelineNodeTypeARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelineNodeTypeARM.html), [VkDataGraphPipelineSingleNodeConnectionARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelineSingleNodeConnectionARM.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
