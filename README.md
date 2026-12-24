<h1>
<p align="center">
  <br>ezfsort
</h1>
  <p align="center">
    <br />
	ezfsort is an easy way of sorting a directory.
    <br />
    <a href="#about">About</a>
    <a href="#installation">Installation and Usage</a>
  </p>
</p>

## About
ezfsort is a simple, minimalistic file sorter written in GO.
Files are sorted by extension type. Upon sorting, files are moved into a folder named with respect to said file type.

## Installation
`fsort` is intended to be ran in the same directory you would like to be sorting. To install, do the following:
1. Clone the repository.
2. Run `fsort -ext [.extension] -ext [.extension] ...`, where each type of file you would like to sort is following the `-ext` flag (ex. `fsort -ext .pdf -ext .png -ext .jpg`).
