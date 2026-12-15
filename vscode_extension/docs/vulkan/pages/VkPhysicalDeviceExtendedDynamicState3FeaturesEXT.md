[**VkPhysicalDeviceExtendedDynamicState3FeaturesEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceExtendedDynamicState3FeaturesEXT.html) — Structure describing what extended dynamic state is supported by the implementation

The `VkPhysicalDeviceExtendedDynamicState3FeaturesEXT` structure is defined as:

```c
// Provided by VK_EXT_extended_dynamic_state3
typedef struct VkPhysicalDeviceExtendedDynamicState3FeaturesEXT {
    VkStructureType sType;
    void* pNext;
    VkBool32 extendedDynamicState3TessellationDomainOrigin;
    VkBool32 extendedDynamicState3DepthClampEnable;
    VkBool32 extendedDynamicState3PolygonMode;
    VkBool32 extendedDynamicState3RasterizationSamples;
    VkBool32 extendedDynamicState3SampleMask;
    VkBool32 extendedDynamicState3AlphaToCoverageEnable;
    VkBool32 extendedDynamicState3AlphaToOneEnable;
    VkBool32 extendedDynamicState3LogicOpEnable;
    VkBool32 extendedDynamicState3ColorBlendEnable;
    VkBool32 extendedDynamicState3ColorBlendEquation;
    VkBool32 extendedDynamicState3ColorWriteMask;
    VkBool32 extendedDynamicState3RasterizationStream;
    VkBool32 extendedDynamicState3ConservativeRasterizationMode;
    VkBool32 extendedDynamicState3ExtraPrimitiveOverestimationSize;
    VkBool32 extendedDynamicState3DepthClipEnable;
    VkBool32 extendedDynamicState3SampleLocationsEnable;
    VkBool32 extendedDynamicState3ColorBlendAdvanced;
    VkBool32 extendedDynamicState3ProvokingVertexMode;
    VkBool32 extendedDynamicState3LineRasterizationMode;
    VkBool32 extendedDynamicState3LineStippleEnable;
    VkBool32 extendedDynamicState3DepthClipNegativeOneToOne;
    VkBool32 extendedDynamicState3ViewportWScalingEnable;
    VkBool32 extendedDynamicState3ViewportSwizzle;
    VkBool32 extendedDynamicState3CoverageToColorEnable;
    VkBool32 extendedDynamicState3CoverageToColorLocation;
    VkBool32 extendedDynamicState3CoverageModulationMode;
    VkBool32 extendedDynamicState3CoverageModulationTableEnable;
    VkBool32 extendedDynamicState3CoverageModulationTable;
    VkBool32 extendedDynamicState3CoverageReductionMode;
    VkBool32 extendedDynamicState3RepresentativeFragmentTestEnable;
    VkBool32 extendedDynamicState3ShadingRateImageEnable;
} VkPhysicalDeviceExtendedDynamicState3FeaturesEXT;
```

## Members

This structure describes the following features:

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `extendedDynamicState3TessellationDomainOrigin` indicates that the implementation supports the following dynamic state:

  - [VK\_DYNAMIC\_STATE\_TESSELLATION\_DOMAIN\_ORIGIN\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html)
- `extendedDynamicState3DepthClampEnable` indicates that the implementation supports the following dynamic state:

  - [VK\_DYNAMIC\_STATE\_DEPTH\_CLAMP\_ENABLE\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html)
- `extendedDynamicState3PolygonMode` indicates that the implementation supports the following dynamic state:

  - [VK\_DYNAMIC\_STATE\_POLYGON\_MODE\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html)
- `extendedDynamicState3RasterizationSamples` indicates that the implementation supports the following dynamic state:

  - [VK\_DYNAMIC\_STATE\_RASTERIZATION\_SAMPLES\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html)
- `extendedDynamicState3SampleMask` indicates that the implementation supports the following dynamic state:

  - [VK\_DYNAMIC\_STATE\_SAMPLE\_MASK\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html)
- `extendedDynamicState3AlphaToCoverageEnable` indicates that the implementation supports the following dynamic state:

  - [VK\_DYNAMIC\_STATE\_ALPHA\_TO\_COVERAGE\_ENABLE\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html)
- `extendedDynamicState3AlphaToOneEnable` indicates that the implementation supports the following dynamic state:

  - [VK\_DYNAMIC\_STATE\_ALPHA\_TO\_ONE\_ENABLE\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html)
- `extendedDynamicState3LogicOpEnable` indicates that the implementation supports the following dynamic state:

  - [VK\_DYNAMIC\_STATE\_LOGIC\_OP\_ENABLE\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html)
- `extendedDynamicState3ColorBlendEnable` indicates that the implementation supports the following dynamic state:

  - [VK\_DYNAMIC\_STATE\_COLOR\_BLEND\_ENABLE\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html)
- `extendedDynamicState3ColorBlendEquation` indicates that the implementation supports the following dynamic state:

  - [VK\_DYNAMIC\_STATE\_COLOR\_BLEND\_EQUATION\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html)
- `extendedDynamicState3ColorWriteMask` indicates that the implementation supports the following dynamic state:

  - [VK\_DYNAMIC\_STATE\_COLOR\_WRITE\_MASK\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html)
- `extendedDynamicState3RasterizationStream` indicates that the implementation supports the following dynamic state:

  - [VK\_DYNAMIC\_STATE\_RASTERIZATION\_STREAM\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html)
- `extendedDynamicState3ConservativeRasterizationMode` indicates that the implementation supports the following dynamic state:

  - [VK\_DYNAMIC\_STATE\_CONSERVATIVE\_RASTERIZATION\_MODE\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html)
- `extendedDynamicState3ExtraPrimitiveOverestimationSize` indicates that the implementation supports the following dynamic state:

  - [VK\_DYNAMIC\_STATE\_EXTRA\_PRIMITIVE\_OVERESTIMATION\_SIZE\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html)
- `extendedDynamicState3DepthClipEnable` indicates that the implementation supports the following dynamic state:

  - [VK\_DYNAMIC\_STATE\_DEPTH\_CLIP\_ENABLE\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html)
- `extendedDynamicState3SampleLocationsEnable` indicates that the implementation supports the following dynamic state:

  - [VK\_DYNAMIC\_STATE\_SAMPLE\_LOCATIONS\_ENABLE\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html)
- `extendedDynamicState3ColorBlendAdvanced` indicates that the implementation supports the following dynamic state:

  - [VK\_DYNAMIC\_STATE\_COLOR\_BLEND\_ADVANCED\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html)
- `extendedDynamicState3ProvokingVertexMode` indicates that the implementation supports the following dynamic state:

  - [VK\_DYNAMIC\_STATE\_PROVOKING\_VERTEX\_MODE\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html)
- `extendedDynamicState3LineRasterizationMode` indicates that the implementation supports the following dynamic state:

  - [VK\_DYNAMIC\_STATE\_LINE\_RASTERIZATION\_MODE\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html)
- `extendedDynamicState3LineStippleEnable` indicates that the implementation supports the following dynamic state:

  - [VK\_DYNAMIC\_STATE\_LINE\_STIPPLE\_ENABLE\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html)
- `extendedDynamicState3DepthClipNegativeOneToOne` indicates that the implementation supports the following dynamic state:

  - [VK\_DYNAMIC\_STATE\_DEPTH\_CLIP\_NEGATIVE\_ONE\_TO\_ONE\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html)
- `extendedDynamicState3ViewportWScalingEnable` indicates that the implementation supports the following dynamic state:

  - [VK\_DYNAMIC\_STATE\_VIEWPORT\_W\_SCALING\_ENABLE\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html)
- `extendedDynamicState3ViewportSwizzle` indicates that the implementation supports the following dynamic state:

  - [VK\_DYNAMIC\_STATE\_VIEWPORT\_SWIZZLE\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html)
- `extendedDynamicState3CoverageToColorEnable` indicates that the implementation supports the following dynamic state:

  - [VK\_DYNAMIC\_STATE\_COVERAGE\_TO\_COLOR\_ENABLE\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html)
- `extendedDynamicState3CoverageToColorLocation` indicates that the implementation supports the following dynamic state:

  - [VK\_DYNAMIC\_STATE\_COVERAGE\_TO\_COLOR\_LOCATION\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html)
- `extendedDynamicState3CoverageModulationMode` indicates that the implementation supports the following dynamic state:

  - [VK\_DYNAMIC\_STATE\_COVERAGE\_MODULATION\_MODE\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html)
- `extendedDynamicState3CoverageModulationTableEnable` indicates that the implementation supports the following dynamic state:

  - [VK\_DYNAMIC\_STATE\_COVERAGE\_MODULATION\_TABLE\_ENABLE\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html)
- `extendedDynamicState3CoverageModulationTable` indicates that the implementation supports the following dynamic state:

  - [VK\_DYNAMIC\_STATE\_COVERAGE\_MODULATION\_TABLE\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html)
- `extendedDynamicState3CoverageReductionMode` indicates that the implementation supports the following dynamic state:

  - [VK\_DYNAMIC\_STATE\_COVERAGE\_REDUCTION\_MODE\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html)
- `extendedDynamicState3RepresentativeFragmentTestEnable` indicates that the implementation supports the following dynamic state:

  - [VK\_DYNAMIC\_STATE\_REPRESENTATIVE\_FRAGMENT\_TEST\_ENABLE\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html)
- `extendedDynamicState3ShadingRateImageEnable` indicates that the implementation supports the following dynamic state:

  - [VK\_DYNAMIC\_STATE\_SHADING\_RATE\_IMAGE\_ENABLE\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkDynamicState.html)

## Description

If the `VkPhysicalDeviceExtendedDynamicState3FeaturesEXT` structure is included in the `pNext` chain of the [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html) structure passed to [vkGetPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceFeatures2.html), it is filled in to indicate whether each corresponding feature is supported. If the application wishes to use a [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html) with any features described by `VkPhysicalDeviceExtendedDynamicState3FeaturesEXT`, it **must** add an instance of the structure, with the desired feature members set to [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html), to the `pNext` chain of [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html) when creating the [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html).

## See Also

[VK\_EXT\_extended\_dynamic\_state3](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_extended_dynamic_state3.html), [VkBool32](https://docs.vulkan.org/refpages/latest/refpages/source/VkBool32.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)
