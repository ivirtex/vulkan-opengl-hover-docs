[**VkFrameBoundaryTensorsARM**](https://docs.vulkan.org/refpages/latest/refpages/source/VkFrameBoundaryTensorsARM.html) — Add tensor frame boundary information to queue submissions

The `VkFrameBoundaryTensorsARM` structure is defined as:

```c
// Provided by VK_EXT_frame_boundary with VK_ARM_tensors
typedef struct VkFrameBoundaryTensorsARM {
    VkStructureType sType;
    const void* pNext;
    uint32_t tensorCount;
    const VkTensorARM* pTensors;
} VkFrameBoundaryTensorsARM;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `tensorCount` is the number of tensors that store frame results.
- `pTensors` is a pointer to an array of [VkTensorARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorARM.html) objects with tensorCount entries.

## See Also

[VK\_ARM\_tensors](https://docs.vulkan.org/refpages/latest/refpages/source/VK_ARM_tensors.html), [VK\_EXT\_frame\_boundary](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_frame_boundary.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [VkTensorARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorARM.html)
