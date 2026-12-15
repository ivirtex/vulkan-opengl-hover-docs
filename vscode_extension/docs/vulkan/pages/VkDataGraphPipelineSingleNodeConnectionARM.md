[**VkDataGraphPipelineSingleNodeConnectionARM**](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelineSingleNodeConnectionARM.html) — Structure describing a single connection between a data graph node and the pipeline layout of a graph pipeline

The `VkDataGraphPipelineSingleNodeConnectionARM` structure is defined as:

```c
// Provided by VK_ARM_data_graph_optical_flow
typedef struct VkDataGraphPipelineSingleNodeConnectionARM {
    VkStructureType sType;
    void* pNext;
    uint32_t set;
    uint32_t binding;
    VkDataGraphPipelineNodeConnectionTypeARM connection;
} VkDataGraphPipelineSingleNodeConnectionARM;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `set` is the descriptor set number of the graph pipeline layout resource to be connected to this connection point.
- `binding` is the binding number of the graph pipeline layout resource to be connected to this connection point.
- `connection` is a [VkDataGraphPipelineNodeConnectionTypeARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelineNodeConnectionTypeARM.html) specifying the connection point to link to a graph pipeline layout resource.

## See Also

[VK\_ARM\_data\_graph\_optical\_flow](https://docs.vulkan.org/refpages/latest/refpages/source/VK_ARM_data_graph_optical_flow.html), [VkDataGraphPipelineNodeConnectionTypeARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelineNodeConnectionTypeARM.html), [VkDataGraphPipelineSingleNodeCreateInfoARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelineSingleNodeCreateInfoARM.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
