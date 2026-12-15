[**VkPipelineCacheHeaderVersionDataGraphQCOM**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCacheHeaderVersionDataGraphQCOM.html) — Structure describing the layout of the pipeline cache header for data graphs

The data graph pipeline cache header is defined as:

```c
// Provided by VK_QCOM_data_graph_model
typedef struct VkPipelineCacheHeaderVersionDataGraphQCOM {
    uint32_t headerSize;
    VkPipelineCacheHeaderVersion headerVersion;
    VkDataGraphModelCacheTypeQCOM cacheType;
    uint32_t cacheVersion;
    uint32_t toolchainVersion[VK_DATA_GRAPH_MODEL_TOOLCHAIN_VERSION_LENGTH_QCOM];
} VkPipelineCacheHeaderVersionDataGraphQCOM;
```

## Members

- `headerSize` is the length in bytes of the pipeline cache header.
- `headerVersion` is a [VkPipelineCacheHeaderVersion](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCacheHeaderVersion.html) value specifying the version of the header. A consumer of the pipeline cache **should** use the cache version to interpret the remainder of the cache header. `headerVersion` **must** be written as exactly 4 bytes.
- `cacheType` is the [VkDataGraphModelCacheTypeQCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphModelCacheTypeQCOM.html) type of data graph cache encoded in the data.
- `cacheVersion` is the version of the encoding of the data graph cache.
- `toolchainVersion` is a null-terminated UTF-8 string specifying the version of the compiler that built the data graph cache.

## Description

The application **should** verify that the header info is compatible with the [VkDataGraphProcessingEngineCreateInfoARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphProcessingEngineCreateInfoARM.html) passed during pipeline creation. Implementations **may** return [VK\_PIPELINE\_COMPILE\_REQUIRED\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkResult.html) from [vkCreateDataGraphPipelinesARM](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreateDataGraphPipelinesARM.html) if the cache is not compatible.

> This cache type is built using offline compilation, therefore Vulkan does not define engine compatibility. The application should refer to the offline compiler used to create the cache for guidance on compatibility.

Unlike most structures declared by the Vulkan API, all fields of this structure are written with the least significant byte first, regardless of host byte-order.

The C language specification does not define the packing of structure members. This layout assumes tight structure member packing, with members laid out in the order listed in the structure, and the intended size of the structure is 28 bytes. If a compiler produces code that diverges from that pattern, applications **must** employ another method to set values at the correct offsets.

### Valid Usage

- The [dataGraphModel](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-dataGraphModelQCOM) feature **must** be enabled
- `headerSize` **must** be 28
- `headerVersion` **must** be [VK\_PIPELINE\_CACHE\_HEADER\_VERSION\_DATA\_GRAPH\_QCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCacheHeaderVersion.html)
- `headerSize` **must** not exceed the size of the pipeline cache

## See Also

[VK\_QCOM\_data\_graph\_model](https://docs.vulkan.org/refpages/latest/refpages/source/VK_QCOM_data_graph_model.html), [VkDataGraphModelCacheTypeQCOM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphModelCacheTypeQCOM.html), [VkPipelineCacheHeaderVersion](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCacheHeaderVersion.html)
