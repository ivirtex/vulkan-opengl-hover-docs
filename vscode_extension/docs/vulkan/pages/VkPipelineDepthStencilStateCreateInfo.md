[**VkPipelineDepthStencilStateCreateInfo**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineDepthStencilStateCreateInfo.html) — Structure specifying parameters of a newly created pipeline depth stencil state

The `VkPipelineDepthStencilStateCreateInfo` structure is defined as:

```c
// Provided by VK_VERSION_1_0
typedef struct VkPipelineDepthStencilStateCreateInfo {
    VkStructureType sType;
    const void* pNext;
    VkPipelineDepthStencilStateCreateFlags flags;
    VkBool32 depthTestEnable;
    VkBool32 depthWriteEnable;
    VkCompareOp depthCompareOp;
    VkBool32 depthBoundsTestEnable;
    VkBool32 stencilTestEnable;
    VkStencilOpState front;
    VkStencilOpState back;
    float minDepthBounds;
    float maxDepthBounds;
} VkPipelineDepthStencilStateCreateInfo;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `flags` is a bitmask of [VkPipelineDepthStencilStateCreateFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineDepthStencilStateCreateFlagBits.html) specifying additional depth/stencil state information.
- `depthTestEnable` controls whether [depth testing](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#fragops-depth) is enabled.
- `depthWriteEnable` controls whether [depth writes](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#fragops-depth-write) are enabled when `depthTestEnable` is [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html). Depth writes are always disabled when `depthTestEnable` is [VK\_FALSE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_FALSE.html).
- `depthCompareOp` is a [VkCompareOp](https://docs.vulkan.org/refpages/latest/refpages/source/VkCompareOp.html) value specifying the comparison operator to use in the [Depth Comparison](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#fragops-depth-comparison) step of the [depth test](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#fragops-depth).
- `depthBoundsTestEnable` controls whether [depth bounds testing](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#fragops-dbt) is enabled.
- `stencilTestEnable` controls whether [stencil testing](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#fragops-stencil) is enabled.
- `front` and `back` are [VkStencilOpState](https://docs.vulkan.org/refpages/latest/refpages/source/VkStencilOpState.html) values controlling the corresponding parameters of the [stencil test](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#fragops-stencil).
- `minDepthBounds` is the minimum depth bound used in the [depth bounds test](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#fragops-dbt).
- `maxDepthBounds` is the maximum depth bound used in the [depth bounds test](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#fragops-dbt).

### Valid Usage

- If the [`depthBounds`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-depthBounds) feature is not enabled, `depthBoundsTestEnable` **must** be [VK\_FALSE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_FALSE.html)
- If the [`rasterizationOrderDepthAttachmentAccess`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-rasterizationOrderDepthAttachmentAccess) feature is not enabled, `flags` **must** not include [VK\_PIPELINE\_DEPTH\_STENCIL\_STATE\_CREATE\_RASTERIZATION\_ORDER\_ATTACHMENT\_DEPTH\_ACCESS\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineDepthStencilStateCreateFlagBits.html)
- If the [`rasterizationOrderStencilAttachmentAccess`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-rasterizationOrderStencilAttachmentAccess) feature is not enabled, `flags` **must** not include [VK\_PIPELINE\_DEPTH\_STENCIL\_STATE\_CREATE\_RASTERIZATION\_ORDER\_ATTACHMENT\_STENCIL\_ACCESS\_BIT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineDepthStencilStateCreateFlagBits.html)

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VkBool32](https://docs.vulkan.org/refpages/latest/refpages/source/VkBool32.html), [VkCompareOp](https://docs.vulkan.org/refpages/latest/refpages/source/VkCompareOp.html), [VkGraphicsPipelineCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkGraphicsPipelineCreateInfo.html), [VkPipelineDepthStencilStateCreateFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineDepthStencilStateCreateFlags.html), [VkStencilOpState](https://docs.vulkan.org/refpages/latest/refpages/source/VkStencilOpState.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
