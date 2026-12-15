[**VkGpaPerfCounterAMD**](https://docs.vulkan.org/refpages/latest/refpages/source/VkGpaPerfCounterAMD.html) — Structure specifying parameters of a GPA sample

The `VkGpaPerfCounterAMD` structure is defined as:

```c
// Provided by VK_AMD_gpa_interface
typedef struct VkGpaPerfCounterAMD {
    VkGpaPerfBlockAMD blockType;
    uint32_t blockInstance;
    uint32_t eventID;
} VkGpaPerfCounterAMD;
```

## Members

- `blockType` is a [VkGpaPerfBlockAMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkGpaPerfBlockAMD.html) value specifying the GPU block type to sample.
- `blockInstance` is a value specifying which instance of the GPU block to sample.
- `eventID` is a value specifying the hardware-specific identifier of the performance counter to sample.

## See Also

[VK\_AMD\_gpa\_interface](https://docs.vulkan.org/refpages/latest/refpages/source/VK_AMD_gpa_interface.html), [VkGpaPerfBlockAMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkGpaPerfBlockAMD.html), [VkGpaSampleBeginInfoAMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkGpaSampleBeginInfoAMD.html)
