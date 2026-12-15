[**VkPipelineCacheHeaderVersionOne**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCacheHeaderVersionOne.html) — Structure describing the layout of the pipeline cache header

Version one of the pipeline cache header is defined as:

```c
// Provided by VK_VERSION_1_0
typedef struct VkPipelineCacheHeaderVersionOne {
    uint32_t headerSize;
    VkPipelineCacheHeaderVersion headerVersion;
    uint32_t vendorID;
    uint32_t deviceID;
    uint8_t pipelineCacheUUID[VK_UUID_SIZE];
} VkPipelineCacheHeaderVersionOne;
```

## Members

- `headerSize` is the length in bytes of the pipeline cache header.
- `headerVersion` is a [VkPipelineCacheHeaderVersion](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCacheHeaderVersion.html) value specifying the version of the header. A consumer of the pipeline cache **should** use the cache version to interpret the remainder of the cache header. `headerVersion` **must** be written as exactly 4 bytes.
- `vendorID` is the `VkPhysicalDeviceProperties`::`vendorID` of the implementation.
- `deviceID` is the `VkPhysicalDeviceProperties`::`deviceID` of the implementation.
- `pipelineCacheUUID` is the `VkPhysicalDeviceProperties`::`pipelineCacheUUID` of the implementation.

## Description

Unlike most structures declared by the Vulkan API, all fields of this structure are written with the least significant byte first, regardless of host byte-order.

The C language specification does not define the packing of structure members. This layout assumes tight structure member packing, with members laid out in the order listed in the structure, and the intended size of the structure is 32 bytes. If a compiler produces code that diverges from that pattern, applications **must** employ another method to set values at the correct offsets.

### Valid Usage

- `headerSize` **must** be 32
- `headerVersion` **must** be [VK\_PIPELINE\_CACHE\_HEADER\_VERSION\_ONE](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCacheHeaderVersion.html)
- `headerSize` **must** not exceed the size of the pipeline cache

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VkPipelineCacheHeaderVersion](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCacheHeaderVersion.html)
